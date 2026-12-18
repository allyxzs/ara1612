package main
import ("errors";"math")
var fieldKeys=[]string{"frequencyHz","temperatureC","distanceM","levelAt1mDb"}
var outputKeys=[]string{"speed","wavelength","periodMs","travelTime","levelDb"}
var outputUnits=[]string{"m/s","m","ms","s","dB"}
var defaults=[]float64{440,20,10,90}
var mins=[]float64{1,-40,0.1,0}
var maxs=[]float64{20000,60,10000,160}
func validate(v []float64) error { if len(v)!=4 {return errors.New("need 4 inputs")}; for i,x:=range v { if math.IsNaN(x)||math.IsInf(x,0)||x<mins[i]||x>maxs[i] {return errors.New("input out of range: "+fieldKeys[i])} }; return nil }
func calculate(v []float64) []float64 { c:=331.3+0.606*v[1]; return []float64{c,c/v[0],1000/v[0],v[2]/c,v[3]-20*math.Log10(v[2])} }
func demoValues() []float64 { return calculate(defaults) }
