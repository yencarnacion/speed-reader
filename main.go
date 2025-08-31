package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <title>Speed Reader</title>
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <style>
        .spritz {
          border: 1px solid #e9ecef;
          border-radius: 8px;
          padding: 12px;
          background: #fff;
          max-width: 720px;
          margin: 40px auto;
          box-shadow: 0 2px 10px rgba(0,0,0,0.05);
        }
        .spritz-display {
          font-size: 28px;
          line-height: 1.4;
          text-align: center;
          font-weight: 500;
          letter-spacing: 0.2px;
          min-height: 1.8em;
          margin-bottom: 8px;
          font-family: system-ui, -apple-system, Segoe UI, Roboto, Helvetica, Arial, sans-serif;
          word-break: break-word;
        }
        .spritz-display .orp {
          color: #e74c3c;
        }
        .spritz-controls {
          display: flex;
          align-items: center;
          gap: 12px;
          margin-top: 10px;
          flex-wrap: wrap;
        }
        .spritz-controls .form-range {
          width: 220px;
        }
        .spritz-meta {
          font-size: 12px;
          color: #6c757d;
          margin-top: 6px;
        }
        button {
          padding: 6px 10px;
          border-radius: 8px;
          border: 1px solid #e9ecef;
          background: #f8f9fa;
          cursor: pointer;
        }
        button:active { transform: translateY(1px); }
        input[type="range"] { accent-color: #0d6efd; }
        .container { padding: 0 16px; }
    </style>
</head>
<body>
    <div class="container">
        <div id="spritz-host"></div>
    </div>
    <script>
        // Minimal spritz-like widget (inspired by Glance-Bookmarklet)
        function createSpritzWidget () {
          const root = document.createElement('div');
          root.className = 'spritz';

          const display = document.createElement('div');
          display.className = 'spritz-display';

          const meta = document.createElement('div');
          meta.className = 'spritz-meta';

          const controls = document.createElement('div');
          controls.className = 'spritz-controls';

          const play = document.createElement('button');
          play.textContent = 'Play';

          const wpmLabel = document.createElement('span');
          wpmLabel.textContent = 'WPM';

          const wpm = document.createElement('input');
          wpm.type = 'range';
          wpm.className = 'form-range';
          wpm.min = '150';
          wpm.max = '1000';
          wpm.step = '50';
          wpm.value = '200';

          const wpmVal = document.createElement('span');
          wpmVal.textContent = '200';

          const wpmMinus50 = document.createElement('button');
          wpmMinus50.textContent = '-50';

          const wpmPlus50 = document.createElement('button');
          wpmPlus50.textContent = '+50';

          const prog = document.createElement('input');
          prog.type = 'range';
          prog.min = '0';
          prog.max = '100';
          prog.step = '1';
          prog.value = '0';

          const skipBack10 = document.createElement('button');
          skipBack10.textContent = '-10';

          const skipFwd10 = document.createElement('button');
          skipFwd10.textContent = '+10';

          const reset = document.createElement('button');
          reset.textContent = 'Reset';

          controls.appendChild(play);
          controls.appendChild(wpmLabel);
          controls.appendChild(wpmMinus50);
          controls.appendChild(wpm);
          controls.appendChild(wpmPlus50);
          controls.appendChild(wpmVal);
          controls.appendChild(skipBack10);
          controls.appendChild(prog);
          controls.appendChild(skipFwd10);
          controls.appendChild(reset);

          root.appendChild(display);
          root.appendChild(controls);
          root.appendChild(meta);

          let words = [];
          let index = 0;
          let timer = null;
          let running = false;

          function pivotIndex (word) {
            const len = word.length;
            if (len <= 1) return 0;
            if (len <= 5) return 1;
            if (len <= 9) return 2;
            if (len <= 13) return 3;
            return 4;
          }

          function renderWord (word) {
            // NOTE: this regex includes a literal '%' in the char class; keep it as-is.
            const clean = word.replace(/^[^\w$]+|[^\w%\)]+$/g, '');
            const p = Math.min(pivotIndex(clean), Math.max(0, clean.length - 1));
            const left = clean.slice(0, p);
            const pivot = clean.charAt(p) || '';
            const right = clean.slice(p + 1);
            display.innerHTML = left + '<span class="orp">' + pivot + '</span>' + right;
            meta.textContent = (index + 1) + '/' + words.length;
            prog.value = words.length ? Math.round(((index + 1) / words.length) * 100) : 0;
          }

          function baseDelayMs () { return 60000 / parseInt(wpm.value, 10); }

          function extraDelay (word) {
            if (/([\.!?])[\)\]"']*$/.test(word)) return 2.0; // full stop
            if (/[,:;][\)\]"']*$/.test(word)) return 1.5; // comma/colon/semicolon
            if (word.length >= 8) return 1.2; // long words
            return 1.0;
          }

          function tick () {
            if (!running) return;
            if (index >= words.length) {
              running = false;
              play.textContent = 'Play';
              return;
            }
            const word = words[index++];
            renderWord(word);
            const delay = baseDelayMs() * extraDelay(word);
            timer = setTimeout(tick, delay);
          }

          function start () {
            if (!words.length || running) return;
            running = true;
            play.textContent = 'Pause';
            tick();
          }

          function pause () {
            running = false;
            play.textContent = 'Play';
            if (timer) { clearTimeout(timer); timer = null; }
          }

          play.addEventListener('click', () => { if (running) pause(); else start(); });

          reset.addEventListener('click', () => {
            pause();
            index = 0;
            display.textContent = '';
            meta.textContent = '';
            prog.value = '0';
          });

          wpm.addEventListener('input', () => { wpmVal.textContent = wpm.value; });

          function clampWpm (val) {
            const min = parseInt(wpm.min, 10);
            const max = parseInt(wpm.max, 10);
            return Math.max(min, Math.min(max, val));
          }

          function rescheduleIfRunning () {
            if (!running) return;
            if (timer) { clearTimeout(timer); timer = null; }
            timer = setTimeout(tick, baseDelayMs());
          }

          wpmMinus50.addEventListener('click', () => {
            const next = clampWpm(parseInt(wpm.value, 10) - 50);
            wpm.value = String(next);
            wpmVal.textContent = String(next);
            rescheduleIfRunning();
          });

          wpmPlus50.addEventListener('click', () => {
            const next = clampWpm(parseInt(wpm.value, 10) + 50);
            wpm.value = String(next);
            wpmVal.textContent = String(next);
            rescheduleIfRunning();
          });

          function clampIndex (val) {
            if (!words.length) return 0;
            return Math.max(0, Math.min(words.length - 1, val));
          }

          function jumpBy (delta) {
            if (!words.length) return;
            index = clampIndex(index + delta);
            renderWord(words[index]);
            rescheduleIfRunning();
          }

          skipBack10.addEventListener('click', () => jumpBy(-10));
          skipFwd10.addEventListener('click', () => jumpBy(10));

          prog.addEventListener('input', () => {
            if (!words.length) return;
            const pct = parseInt(prog.value, 10) / 100;
            index = Math.floor(pct * words.length);
            if (index >= words.length) index = words.length - 1;
            if (index < 0) index = 0;
            if (!running && words[index]) renderWord(words[index]);
          });

          return {
            root,
            setText: (text) => {
              words = String(text).split(/\s+/).filter(Boolean);
              index = 0;
              display.textContent = '';
              meta.textContent = words.length ? ('0/' + words.length) : '';
              prog.value = '0';
            }
          };
        }

        (function(){
          const widget = createSpritzWidget();
          document.getElementById('spritz-host').appendChild(widget.root);
          widget.setText(__CONTENT__);
        })();
    </script>
</body>
</html>`

func openBrowser(url string) {
	switch runtime.GOOS {
	case "linux":
		_ = exec.Command("xdg-open", url).Start()
	case "darwin":
		_ = exec.Command("open", url).Start()
	case "windows":
		_ = exec.Command("cmd", "/c", "start", url).Start()
	}
}

func main() {
	filePath := flag.String("file", "", "Path to the text file")
	port := flag.Int("port", 8085, "Port to listen on")
	flag.Parse()

	if *filePath == "" {
		log.Fatal("File path is required (use --file)")
	}

	content, err := os.ReadFile(*filePath)
	if err != nil {
		log.Fatalf("Error reading file: %v", err)
	}

	// Safely embed the text into JS using JSON (handles quotes, slashes, newlines, </script>, etc.)
	jsString, err := json.Marshal(string(content)) // -> valid JS string literal, including quotes
	if err != nil {
		log.Fatalf("Error encoding content: %v", err)
	}

	// Replace the placeholder without touching any '%' in the template.
	html := strings.Replace(htmlTemplate, "__CONTENT__", string(jsString), 1)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(html))
	})

	addr := fmt.Sprintf(":%d", *port)

	go func() {
		log.Printf("Serving on http://localhost%s\n", addr)
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	time.Sleep(500 * time.Millisecond)
	openBrowser(fmt.Sprintf("http://localhost:%d", *port))

	select {}
}
