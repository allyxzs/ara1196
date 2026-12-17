
package main
import("encoding/json";"net/http")
func serve(){mux:=http.NewServeMux()
 mux.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html; charset=utf-8");w.Write([]byte(Pagina()))})
 mux.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");w.Write([]byte(`{"ok":true,"agente":"ara1196","porta":11960}`))})
 mux.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){json.NewEncoder(w).Encode(DemoSummary())})
 mux.HandleFunc("/api/guide",func(w http.ResponseWriter,r *http.Request){var in struct{Query string `json:"query"`};json.NewDecoder(r.Body).Decode(&in)
  s,ok:=FindScenario(in.Query);if !ok{w.WriteHeader(404);json.NewEncoder(w).Encode(map[string]any{"error":"unknown scenario","warning":"STRONG DISCLAIMER: This tool does NOT replace emergency services or medical care. In an emergency, call your local emergency number immediately and follow professional guidance."});return}
  json.NewEncoder(w).Encode(map[string]any{"scenario":s.Name,"steps":s.Steps,"dont":s.Dont,"emergency":s.Emergency,"warning":"STRONG DISCLAIMER: This tool does NOT replace emergency services or medical care. In an emergency, call your local emergency number immediately and follow professional guidance."})})
 println("http://127.0.0.1:11960");http.ListenAndServe("127.0.0.1:11960",mux)}
