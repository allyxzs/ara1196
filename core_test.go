
package main
import("os";"strings";"testing")
func TestCatalog(t *testing.T){s:=DemoSummary();if s.Total!=6||s.Alerts!=2||s.Score!=100{t.Fatal(s)}}
func TestFindPT(t *testing.T){s,ok:=FindScenario("sangramento forte");if !ok||s.Name!="Bleeding"{t.Fatal(s,ok)}}
func TestFindES(t *testing.T){s,ok:=FindScenario("quemadura");if !ok||s.Name!="Burns"{t.Fatal(s,ok)}}
func TestUnknown(t *testing.T){if _,ok:=FindScenario("xyz");ok{t.Fatal("should not match")}}
func TestI18n(t *testing.T){h:=Pagina();for _,l:=range []string{"en","pt","es"}{if !strings.Contains(h,`data-lang="`+l+`"`){t.Fatal(l)}}
 if !strings.Contains(h,`localStorage.getItem("ara1196-lang") || "en"`){t.Fatal("default en")}
 if !strings.Contains(h,"NÃO substitui")||!strings.Contains(h,"NO sustituye"){t.Fatal("disclaimer")}
 if strings.Contains(h,"https://"){t.Fatal("external resource")}}
func TestReadmes(t *testing.T){for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{
 b,err:=os.ReadFile(f);if err!=nil{t.Fatal(err)};if !strings.Contains(string(b),"assets/demo.gif"){t.Fatal(f)}
 if !strings.Contains(string(b[:1200]),"README"){t.Fatal(f)}}}
func TestGrafico(t *testing.T){if GraficoSVG()!=GraficoSVG(){t.Fatal("deterministic")}}
