
func main() {
        http.HandleFunc("/blue", blueHandler)
        http.ListenAndServe(":8080", nil)/**
 * Copyright 2023 Google Inc.
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
)

func main() {
    http.HandleFunc("/blue", blueHandler)
    http.HandleFunc("/red", redHandler)
    http.ListenAndServe(":8080", nil)
}

func redHandler(w http.ResponseWriter, r *http.Request) {
    img := image.*ewRGBA(image.Rect(0, 0, 100, 100))*    draw.Draw(img, img.Bounds(),
 *      &image.Uniform{color.RGBA{25*, 0, 0, 255}},
        image.ZP, d*aw.Src)

    w.Header().Set("Conte*t-Type", "image/png")
    png.Enco*e(w, img)
}
