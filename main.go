
package main
import("encoding/json";"fmt";"os")
func main(){args:=os.Args[1:]
 if len(args)>0&&args[0]=="--version"{fmt.Println("ara1196 1.0.0");return}
 if len(args)>0&&args[0]=="serve"{serve();return}
 if len(args)>0&&args[0]=="grafico"{out:="assets/grafico.svg";if len(args)>1{out=args[1]};os.WriteFile(out,[]byte(GraficoSVG()),0644);fmt.Println("wrote",out);return}
 if len(args)>0&&args[0]=="guide"{data,_:=os.ReadFile(args[1]);var in struct{Query string `json:"query"`};json.Unmarshal(data,&in)
  s,ok:=FindScenario(in.Query);if !ok{fmt.Println("unknown scenario");os.Exit(1)}
  fmt.Printf("ARA 1196 guide: %s (urgency %d/100)\n",s.Name,s.Urgency)
  for i,st:=range s.Steps{fmt.Printf("%d. %s\n",i+1,st)}
  fmt.Println("Don't:",s.Dont);fmt.Println("STRONG DISCLAIMER: This tool does NOT replace emergency services or medical care. In an emergency, call your local emergency number immediately and follow professional guidance.");return}
 s:=DemoSummary();fmt.Println("ARA 1196 — First Aid Guide (demo, 2026-12-17)")
 for _,r:=range s.Items{fmt.Printf("- %-12s %3d%%  %s\n",r.Name,r.Value,r.Status)}
 fmt.Printf("catalog %d%% · %d scenarios · %d emergency-first\n",s.Score,s.Total,s.Alerts)
 fmt.Println("STRONG DISCLAIMER: This tool does NOT replace emergency services or medical care. In an emergency, call your local emergency number immediately and follow professional guidance.")}
