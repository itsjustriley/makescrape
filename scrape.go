package main

import (
    "encoding/json"
    "fmt"
    "os"
    "strconv"
    "strings"
    "github.com/gocolly/colly"
)

//  selector for wiki image of the day : #mp-tfp > table > tbody > tr > td:nth-child(1) > span > a > img
// example at the selector: 
// <img alt="Australian brushturkey" src="//upload.wikimedia.org/wikipedia/commons/thumb/9/93/Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg/500px-Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg" decoding="async" width="500" height="333" class="mw-file-element" srcset="//upload.wikimedia.org/wikipedia/commons/thumb/9/93/Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg/960px-Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg 1.5x, //upload.wikimedia.org/wikipedia/commons/thumb/9/93/Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg/1000px-Australian_brushturkey_%28Alectura_lathami%29_female_Atherton.jpg 2x" data-file-width="5746" data-file-height="3830">


type Image struct {
    URL string `json:"url"`
    Width int `json:"width"`
    Height int `json:"height"`
    AltText string `json:"altText"`
}

// main() contains code adapted from example found in Colly's docs:
// http://go-colly.org/docs/examples/basic/
func main() {
	// Instantiate default collector
	c := colly.NewCollector()

    // holder for scraped data so we can serialize after visit completes
    var wikiImageOfTheDay Image

	// On every a element which has href attribute call callback
	c.OnHTML("#mp-tfp > table > tbody > tr > td:nth-child(1) > span > a > img", func(e *colly.HTMLElement) {
              	src := e.Attr("src")
								if strings.HasPrefix(src, "//") {
									src = "https:" + src
								}

								width, _ := strconv.Atoi(e.Attr("width"))
								height, _ := strconv.Atoi(e.Attr("height"))

                                wikiImageOfTheDay = Image{
                                    URL: src,
                                    Width: width,
                                    Height: height,
                                    AltText: e.Attr("alt"),
                                }

                                fmt.Printf("Wikipedia's Image of the Day: %q\n %s\n w: %d h: %d\n", wikiImageOfTheDay.AltText, wikiImageOfTheDay.URL, wikiImageOfTheDay.Width, wikiImageOfTheDay.Height)
	})

	// Before making a request print "Visiting ..."
	c.OnRequest(func(r *colly.Request) {
		fmt.Println("Visiting", r.URL.String())
	})

	// Start scraping on https://hackerspaces.org
	c.Visit("https://en.wikipedia.org/wiki/Main_Page")

    data, err := json.MarshalIndent(wikiImageOfTheDay, "", "  ")
    if err != nil {
        fmt.Println("error converting to JSON:", err)
        return
    }
    fmt.Println(string(data))

		// 0644 is 0 for octal, 6 for owner read+write, 4 for group read, and 4 for other read
    if err := os.WriteFile("output.json", data, 0644); err != nil {
        fmt.Println("error writing output.json:", err)
    }
}
