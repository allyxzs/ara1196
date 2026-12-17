
package main
import "strings"
type Scenario struct{Name string `json:"name"`;Aliases []string;Urgency int;Emergency bool;Steps []string;Dont string}
var Catalog=[]Scenario{
 {"Bleeding",[]string{"bleeding","sangramento","sangrado","cut"},90,true,[]string{"Call emergency services if bleeding is heavy or does not stop.","Apply firm pressure with a clean cloth.","Keep pressure and raise the limb if possible.","Do not remove soaked cloth; add more on top."},"Do not apply a tourniquet unless trained and bleeding is life-threatening."},
 {"Burns",[]string{"burn","queimadura","quemadura"},70,false,[]string{"Cool under running water for at least 10 minutes.","Remove jewellery near the burn if easy.","Cover loosely with a clean, non-fluffy dressing.","Seek care for large, deep, facial or hand burns."},"Do not apply ice, butter or toothpaste."},
 {"Sprain",[]string{"sprain","entorse","esguince","twisted"},50,false,[]string{"Rest the joint.","Apply a cold pack wrapped in cloth.","Compress gently if trained.","Elevate and seek care if you cannot bear weight."},"Do not force movement or apply heat in the first day."},
 {"Fainting",[]string{"faint","desmaio","desmayo"},60,false,[]string{"Lay the person down and raise legs if breathing normally.","Loosen tight clothing and give fresh air.","If not recovering quickly or not breathing normally, call emergency services."},"Do not give food or drink until fully recovered."},
 {"Choking",[]string{"choking","engasgo","atragantamiento"},100,true,[]string{"Call emergency services.","Encourage coughing if they can cough.","If trained, give back blows and abdominal thrusts per current training.","Start CPR if they become unresponsive and you are trained."},"Do not do a blind finger sweep."},
 {"Fever",[]string{"fever","febre","fiebre"},40,false,[]string{"Rest and drink fluids.","Monitor temperature and symptoms.","Seek medical care for infants, confusion, rash, breathing difficulty or persistent fever."},"Do not exceed medicine label doses."},
}
func FindScenario(q string)(Scenario,bool){q=strings.ToLower(strings.TrimSpace(q))
 for _,s:=range Catalog{for _,al:=range s.Aliases{if strings.Contains(q,al){return s,true}}}
 return Scenario{},false}
type Row struct{Name string `json:"name"`;Status string `json:"status"`;Value int `json:"value"`}
type Summary struct{Score int `json:"score"`;Total int `json:"total"`;Alerts int `json:"alerts"`;Items []Row `json:"items"`}
func DemoSummary()Summary{rows:=[]Row{};alerts:=0
 for _,s:=range Catalog{st:="ok";if s.Emergency{st="critical";alerts++}else if s.Urgency>=60{st="attention"}
  rows=append(rows,Row{s.Name,st,s.Urgency})}
 return Summary{100,len(rows),alerts,rows}}
