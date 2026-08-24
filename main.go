        http.HandleFunc("/blue", blueHandler)
13
http.HandleFunc("/red", redHandler)
14
http.ListenAndServe(":8080", nil)
15
}
16
 
17
func blueHandler(w http.ResponseWriter, r *http.Request) {
18
img := image.NewRGBA(image.Rect(0, 0, 100, 100))
19
draw.Draw(img, img.Bounds(),
20
&image.Uniform{color.RGBA{0, 0, 255, 255}},
21
image.Point{},
22
draw.Src)
23
 
24
w.Header().Set("Content-Type", "image/png")
25
png.Encode(w, img)
26
}
27
 
28
func redHandler(w http.ResponseWriter, r *http.Request) {
29
img := image.NewRGBA(image.Rect(0, 0, 100, 100))
30
draw.Draw(img, img.Bounds(),
31
&image.Uniform{color.RGBA{255, 0, 0, 255}},
32
image.Point{},
33
draw.Src)
34
 
35
w.Header().Set("Content-Type", "image/png")
36
png.Encode(w, img)
37
}
