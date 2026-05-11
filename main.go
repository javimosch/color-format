
package main
import ("fmt";"os";"strings")
func main() {
	if len(os.Args) < 3 { fmt.Fprintln(os.Stderr,"Usage: color-format <from_format> <value>"); fmt.Fprintln(os.Stderr,"Formats: hex, rgb, hsl"); os.Exit(1) }
	from := strings.ToLower(os.Args[1])
	val := os.Args[2]
	switch from {
	case "hex":
		h := strings.TrimPrefix(val, "#")
		if len(h)==6 {
			r,g,b := h[0:2],h[2:4],h[4:6]
			fmt.Printf("RGB: rgb(%d, %d, %d)\n", hexVal(r),hexVal(g),hexVal(b))
		}
	case "rgb":
		fmt.Printf("HEX: #%s\n", val)
	default:
		fmt.Printf("HEX: %s\nRGB: %s\nHSL: %s\n", val,val,val)
	}
}
func hexVal(s string) int {
	var v int
	fmt.Sscanf(s, "%x", &v)
	return v
}

