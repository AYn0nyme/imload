package routing

import (
	"errors"
	"fmt"
	"image"
	"imload/iimage"
	"math/rand/v2"
	"mime"
	"net/http"
	"strconv"
	"strings"

	_ "image/png"
	_ "image/jpeg"
	_ "image/gif"
)

type Router struct {
	mux    *http.ServeMux
	server *http.Server
}

func randomName() string {
	var chars []rune
	for i := 'a'; i <= 'z'; i ++ {
		chars = append(chars, i)
	}
	for i := 'A'; i <= 'Z'; i ++ {
		chars = append(chars, i)
	}
	for i := '0'; i <= '9'; i ++ {
		chars = append(chars, i)
	}

	var s strings.Builder

	for {
		if s.Len() == 34 {
			return s.String()
		}
		s.WriteRune(chars[rand.IntN(len(chars))])
	}
}

func (r *Router) Init() {
	r.mux = http.NewServeMux()
	r.server = &http.Server{
		Addr:    ":3469",
		Handler: r.mux,
	}

	r.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/image/") {
			imgWanted := strings.Split(r.URL.Path, "/") // ImageWanted
			n, content := iimage.ReadImage(imgWanted[2])
			if n == 0 {
				http.Error(w, fmt.Sprintf(`{"message":"could not read %s","success":false}`, imgWanted[2]), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", mime.TypeByExtension(imgWanted[2]))
			w.Header().Set("Content-Length", strconv.Itoa(n))

			w.WriteHeader(200)
			w.Write(content)
		}
	})

	r.mux.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()

		var img       image.Image
		var err       error
		var imgName   string
		var imgFormat string

		imgFormat = r.Header.Get("Content-Type")

		if r.URL.Query().Get("name") != "" {
			imgName = r.URL.Query().Get("name")
		} else {
			imgName = randomName()
		}

		img, _, err = image.Decode(r.Body)
		if errors.Is(err, image.ErrFormat) {
			http.Error(w, `{"message":"expected png, jpg or gif.","success":false}`, http.StatusExpectationFailed)
			return
		} else if err != nil {
			http.Error(w, fmt.Sprintf(`{"message":"%s",success:false}`, err), http.StatusInternalServerError)
			return
		}
		// Upload file to folder
		err, imgName = iimage.UploadImage(img, imgFormat, imgName)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"message":"%s",success:false}`, err), http.StatusInternalServerError)
		}

		w.WriteHeader(201)
		w.Write([]byte(imgName))
	})
}

func (r *Router) Start() {
	r.server.ListenAndServe()
}
