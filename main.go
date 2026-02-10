package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"sync"
	"time"
)

// Link represents a single link
type Link struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Icon  string `json:"icon"`
	Clicks int   `json:"clicks"`
}

// ClickEvent represents a click tracking event
type ClickEvent struct {
	LinkTitle string    `json:"link"`
	Timestamp time.Time `json:"timestamp"`
}

// App holds application state
type App struct {
	links       []Link
	clickEvents []ClickEvent
	mu          sync.RWMutex
}

func NewApp() *App {
	return &App{
		links: []Link{
			{Title: "🌐 Website", URL: "https://yourwebsite.com", Icon: "🌐", Clicks: 0},
			{Title: "📝 Blog", URL: "https://yourblog.com", Icon: "📝", Clicks: 0},
			{Title: "📧 Email Me", URL: "mailto:your@email.com", Icon: "📧", Clicks: 0},
			{Title: "💼 Portfolio", URL: "https://yourportfolio.com", Icon: "💼", Clicks: 0},
			{Title: "🎥 YouTube Channel", URL: "https://youtube.com/@yourchannel", Icon: "🎥", Clicks: 0},
		},
		clickEvents: make([]ClickEvent, 0),
	}
}

func (app *App) handleHome(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Your Name - Links</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }

        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
            padding: 20px;
        }

        .container {
            max-width: 680px;
            width: 100%;
            animation: fadeIn 0.6s ease-out;
        }

        @keyframes fadeIn {
            from {
                opacity: 0;
                transform: translateY(20px);
            }
            to {
                opacity: 1;
                transform: translateY(0);
            }
        }

        .profile {
            text-align: center;
            margin-bottom: 32px;
        }

        .avatar {
            width: 120px;
            height: 120px;
            border-radius: 50%;
            border: 4px solid rgba(255, 255, 255, 0.3);
            margin-bottom: 20px;
            object-fit: cover;
            box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
        }

        h1 {
            color: white;
            font-size: 28px;
            margin-bottom: 8px;
            font-weight: 700;
        }

        .bio {
            color: rgba(255, 255, 255, 0.9);
            font-size: 16px;
            line-height: 1.5;
        }

        .links {
            display: flex;
            flex-direction: column;
            gap: 16px;
        }

        .link {
            background: rgba(255, 255, 255, 0.95);
            padding: 18px 24px;
            border-radius: 12px;
            text-decoration: none;
            color: #333;
            font-weight: 600;
            font-size: 16px;
            transition: all 0.3s ease;
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 12px;
            box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
            position: relative;
            overflow: hidden;
        }

        .link::before {
            content: '';
            position: absolute;
            top: 0;
            left: -100%;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.4), transparent);
            transition: left 0.5s ease;
        }

        .link:hover::before {
            left: 100%;
        }

        .link:hover {
            transform: translateY(-2px);
            box-shadow: 0 8px 20px rgba(0, 0, 0, 0.15);
            background: white;
        }

        .link:active {
            transform: translateY(0);
        }

        .link-icon {
            font-size: 20px;
        }

        .click-count {
            font-size: 12px;
            color: #888;
            margin-left: auto;
        }

        .social-links {
            display: flex;
            justify-content: center;
            gap: 16px;
            margin-top: 32px;
        }

        .social-link {
            width: 48px;
            height: 48px;
            border-radius: 50%;
            background: rgba(255, 255, 255, 0.2);
            display: flex;
            align-items: center;
            justify-content: center;
            text-decoration: none;
            transition: all 0.3s ease;
            backdrop-filter: blur(10px);
        }

        .social-link:hover {
            background: rgba(255, 255, 255, 0.3);
            transform: scale(1.1);
        }

        .social-icon {
            font-size: 20px;
            filter: brightness(0) invert(1);
        }

        @media (max-width: 640px) {
            h1 {
                font-size: 24px;
            }

            .link {
                padding: 16px 20px;
                font-size: 15px;
            }
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="profile">
            <img src="https://api.dicebear.com/7.x/avataaars/svg?seed=YourName" alt="Profile" class="avatar">
            <h1>Your Name</h1>
            <p class="bio">Developer • Creator • Enthusiast<br>Check out my links below 👇</p>
        </div>

        <div class="links">
            {{range $index, $link := .Links}}
            <a href="{{$link.URL}}" class="link" target="_blank" rel="noopener noreferrer" 
               onclick="trackClick('{{$link.Title}}'); return true;">
                <span class="link-icon">{{$link.Icon}}</span>
                <span>{{$link.Title}}</span>
                <span class="click-count">{{$link.Clicks}} clicks</span>
            </a>
            {{end}}
        </div>

        <div class="social-links">
            <a href="https://github.com/yourusername" class="social-link" target="_blank" rel="noopener">
                <svg class="social-icon" width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/>
                </svg>
            </a>
            <a href="https://twitter.com/yourusername" class="social-link" target="_blank" rel="noopener">
                <svg class="social-icon" width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M18.244 2.25h3.308l-7.227 8.26 8.502 11.24H16.17l-5.214-6.817L4.99 21.75H1.68l7.73-8.835L1.254 2.25H8.08l4.713 6.231zm-1.161 17.52h1.833L7.084 4.126H5.117z"/>
                </svg>
            </a>
            <a href="https://linkedin.com/in/yourusername" class="social-link" target="_blank" rel="noopener">
                <svg class="social-icon" width="24" height="24" viewBox="0 0 24 24" fill="currentColor">
                    <path d="M20.447 20.452h-3.554v-5.569c0-1.328-.027-3.037-1.852-3.037-1.853 0-2.136 1.445-2.136 2.939v5.667H9.351V9h3.414v1.561h.046c.477-.9 1.637-1.85 3.37-1.85 3.601 0 4.267 2.37 4.267 5.455v6.286zM5.337 7.433c-1.144 0-2.063-.926-2.063-2.065 0-1.138.92-2.063 2.063-2.063 1.14 0 2.064.925 2.064 2.063 0 1.139-.925 2.065-2.064 2.065zm1.782 13.019H3.555V9h3.564v11.452zM22.225 0H1.771C.792 0 0 .774 0 1.729v20.542C0 23.227.792 24 1.771 24h20.451C23.2 24 24 23.227 24 22.271V1.729C24 .774 23.2 0 22.222 0h.003z"/>
                </svg>
            </a>
        </div>
    </div>

    <script>
        function trackClick(linkTitle) {
            fetch('/api/track', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ link: linkTitle })
            }).catch(err => console.error('Tracking failed:', err));
        }
    </script>
</body>
</html>`

	t, err := template.New("home").Parse(tmpl)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	app.mu.RLock()
	data := struct {
		Links []Link
	}{
		Links: app.links,
	}
	app.mu.RUnlock()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	t.Execute(w, data)
}

func (app *App) handleTrack(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var event ClickEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	event.Timestamp = time.Now()

	app.mu.Lock()
	app.clickEvents = append(app.clickEvents, event)
	
	// Update click count for the link
	for i := range app.links {
		if app.links[i].Title == event.LinkTitle {
			app.links[i].Clicks++
			break
		}
	}
	app.mu.Unlock()

	log.Printf("Click tracked: %s at %s", event.LinkTitle, event.Timestamp)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (app *App) handleStats(w http.ResponseWriter, r *http.Request) {
	app.mu.RLock()
	defer app.mu.RUnlock()

	stats := struct {
		Links       []Link       `json:"links"`
		TotalClicks int          `json:"total_clicks"`
		Events      []ClickEvent `json:"recent_events"`
	}{
		Links:       app.links,
		TotalClicks: len(app.clickEvents),
		Events:      app.clickEvents,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func main() {
	app := NewApp()

	http.HandleFunc("/", app.handleHome)
	http.HandleFunc("/api/track", app.handleTrack)
	http.HandleFunc("/api/stats", app.handleStats)

	port := ":8080"
	log.Printf("Server starting on http://localhost%s", port)
	log.Printf("Stats available at http://localhost%s/api/stats", port)
	
	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
