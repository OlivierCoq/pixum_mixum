package main

import (
	"encoding/json"
	"fmt"

	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/joho/godotenv"

	tea "github.com/charmbracelet/bubbletea"
)

/*
This model defines the state of our application.
In this case, we are building an app that pulls images from the Picsum API,
send it to the Imagga API to check if it has trees, and then display the results in a terminal interface.

The model will include:
- The current image URL
- The result of the image recognition (does it have trees or not)
- Any error messages that may occur during the API calls
- A loading state to indicate if an image is being fetched
- An index to keep track of the current image

The model will also include methods to update the state based on user interactions and API responses.

ALL Charm Bubble Tea apps use these three main components:
1. Model: This is the state of your application. It holds all the data that your app needs to function.
2. Update: This is a function that takes a message (which can be a user input, an API response, etc.) and updates the model accordingly.
3. View: This is a function that takes the current state of the model and returns a string that represents what should be displayed in the terminal.
*/

type model struct {
	imageURL     string
	hasTrees     bool
	errorMessage string
	isLoading    bool
	index        int
}

func initialModel() model {
	return model{
		imageURL:     "",
		hasTrees:     false,
		errorMessage: "",
		isLoading:    false,
		index:        229,
	}
}

// Grab image from the Picsum API, send it to the Imagga API, and update the model with the results.
func (m model) loadImage() tea.Cmd {
	// This function will be called when the user wants to load a new image.
	// It will set isLoading to true, and then make the API calls to fetch the image and analyze it.

	// Grabbing an image from the Picsum API
	picsum_endpoint := "https://picsum.photos/id/" + fmt.Sprint(m.index) + "/info"
	fmt.Printf("Fetching image from Picsum API: %s\n", picsum_endpoint)

	pu, err := url.Parse(picsum_endpoint)
	if err != nil {
		m.errorMessage = fmt.Sprintf("Error parsing Picsum URL: %v", err)
		m.isLoading = false
		return nil
	}

	fmt.Printf("Sending GET request to Picsum API: %s\n", pu.String())

	_, err = http.NewRequest(http.MethodGet, pu.String(), nil)
	if err != nil {
		log.Fatalf("error creating request: %s\n", err)
	}

	client := &http.Client{}
	resp, err := client.Do(&http.Request{
		Method: http.MethodGet,
		URL:    pu,
	})
	if err != nil {
		log.Fatalf("error making request: %s\n", err)
	}

	defer resp.Body.Close()

	// fmt.Printf("Received response from Picsum API with status code: %d\n", resp.StatusCode)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("error reading response body: %s\n", err)
	}
	fmt.Printf("Picsum response: %s\n", string(body)+"\n")

	// Parse the response from the Picsum API to get the image URL
	var picsumResponse struct {
		ID          string `json:"id"`
		Author      string `json:"author"`
		DownloadURL string `json:"download_url"`
		URL         string `json:"url"`
		Height      int    `json:"height"`
		Width       int    `json:"width"`
	}
	err = json.Unmarshal(body, &picsumResponse)
	if err != nil {
		log.Fatalf("error unmarshalling response body: %s\n", err)
	}
	img := picsumResponse.DownloadURL

	m.imageURL = img
	m.isLoading = true

	endpoint := os.Getenv("IMAGGA_ENDPOINT") + "/v3/tags"
	// fmt.Print("ENV IMAGGA_ENDPOINT: ", os.Getenv("IMAGGA_ENDPOINT"), "\n")

	u, err := url.Parse(endpoint)
	if err != nil {
		m.errorMessage = fmt.Sprintf("Error parsing Imagga URL: %v", err)
		m.isLoading = false
		return nil
	}

	q := u.Query()
	q.Set("image_url", m.imageURL)
	q.Set("model", "light")
	q.Set("include_caption", "true")
	u.RawQuery = q.Encode()

	// fmt.Printf("Sending GET request to Imagga API: %s\n", u.String())

	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		log.Fatalf("error creating request: %s\n", err)
	}

	req.SetBasicAuth(os.Getenv("IMAGGA_API_KEY"), os.Getenv("IMAGGA_API_SECRET"))

	resp, err = client.Do(req)
	if err != nil {
		log.Fatalf("error making request: %s\n", err)
	}
	defer resp.Body.Close()

	// fmt.Printf("Received response from Imagga API with status code: %d\n", resp.StatusCode)
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("error reading response body: %s\n", err)
	}
	fmt.Printf("Imagga response: %s\n", string(body)+"\n")

	// Here we would send the image to the Imagga API for analysis.
	// We would need to read the image data and make a POST request to the Imagga API with the image data.
	// The Imagga API would then return a response indicating whether the image contains trees or not.
	// We would parse the response from the Imagga API and update the hasTrees field in the model accordingly.
	// If there is an error during this process, we would update the errorMessage field in the model.

	// We will use a tea.Cmd to handle the asynchronous operations of fetching the image and analyzing it.
	// The tea.Cmd will return a message that we can handle in the Update function to update the model with the results.

	// update the model with the results from the Imagga API
	// For example, if the Imagga API returns a response that indicates the image contains trees, we would set hasTrees to true.
	// If the Imagga API returns a response that indicates the image does not contain trees, we would set hasTrees to false.
	// If there is an error during this process, we would set errorMessage to the error message returned by the Imagga API.

	updateModel := func(respBody []byte, errorMessage string) tea.Cmd {

		m.errorMessage = errorMessage

		// decode body to check if it has trees

		var imaggaResponse struct {
			Result struct {
				Caption  string `json:"caption"`
				Metadata struct {
					Model   string `json:"model"`
					Schema  string `json:"schema"`
					Version string `json:"version"`
				} `json:"metadata"`
				Tags struct {
					Colors   []string `json:"colors"`
					Extended []string `json:"extended"`
					Mood     []string `json:"mood"`
					Objects  []string `json:"objects"`
					Scene    []string `json:"scene"`
				} `json:"tags"`
			} `json:"result"`
			Status struct {
				Text string `json:"text"`
				Type string `json:"type"`
			} `json:"status"`
		}

		err := json.Unmarshal(respBody, &imaggaResponse)
		if err != nil {
			log.Fatalf("error unmarshalling response body: %s\n", err)
		}

		fmt.Printf("Parsed Imagga response: %+v\n", imaggaResponse)

		acceptable_tags := []string{"tree", "trees", "forest", "woods", "nature", "plant", "plants", "leaf", "leaves"}
		acceptable_objects := []string{"tree", "trees", "forest", "woods", "nature", "plant", "plants", "leaf", "leaves"}
		acceptable_scene := []string{"nature", "outdoor", "landscape", "park", "garden", "forest", "woods", "foggy forest", "tree", "trees"}

		for _, tag := range imaggaResponse.Result.Tags.Extended {
			for _, acceptable_tag := range acceptable_tags {
				if tag == acceptable_tag {
					m.hasTrees = true
					break
				}
			}
			if m.hasTrees {
				break
			}
		}
		for _, object := range imaggaResponse.Result.Tags.Objects {
			for _, acceptable_object := range acceptable_objects {
				if object == acceptable_object {
					m.hasTrees = true
					break
				}
			}
			if m.hasTrees {
				break
			}
		}
		for _, scene := range imaggaResponse.Result.Tags.Scene {
			for _, acceptable_scene := range acceptable_scene {
				if scene == acceptable_scene {
					m.hasTrees = true
					break
				}
			}
			if m.hasTrees {
				break
			}
		}

		m.index++
		m.isLoading = false
		return func() tea.Msg {
			return m
		}
	}

	return updateModel(body, "")
}

// Functions required by Bubble Tea's `tea.Model` interface are Init, Update, and View.
func (m model) Init() tea.Cmd {
	// Just return `nil`, which means "no I/O right now, please." Nothing needs to run on startup.
	/*
		In this case, I/O is literally translated to: Input/Output operations.
		Bubble Tea uses commands (tea.Cmd) to handle side effects and asynchronous operations,
		such as fetching data from an API, reading from a file, or performing network requests.
		By returning nil from the Init function, we are indicating that there are no such operations
		to be performed when the application starts.
	*/
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// This function will handle all the messages that are sent to the application.
	// It will update the state of the model based on the message received, and then return the updated model and any commands that need to be run.

	// For example, if we receive a message that indicates the user wants to load a new image, we would update the imageURL in the model and set isLoading to true while we fetch the image and analyze it.

	// This is where we would also handle any messages that come back from our API calls, such as the result of the image recognition or any error messages.

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "l":

			fmt.Printf("Loading image with index: %d\n", m.index)
			// fmt.Printf("Loading image with index: %d\n", m.index)
			return m, m.loadImage()
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case model:
		// loadImage returns a model as a message; apply it to state.
		return msg, nil
	}

	return m, nil
}

// View
func (m model) View() string {
	// This function will return a string that represents the current state of the application.
	// It will be called every time the state changes, and it should return a string that can be printed to the terminal.

	if m.isLoading {
		// fmt.Println("Loading image and analyzing...\n")
		return "Loading image and analyzing...\n"
	}

	if m.errorMessage != "" {
		return fmt.Sprintf("Error: %s\n", m.errorMessage)
	}

	if m.imageURL == "" {
		return "No image loaded. Press 'l' to load an image. \n"
	}

	result := "does not have trees."
	if m.hasTrees {
		result = "has trees! \n"
	}

	return fmt.Sprintf("Image URL: %s\nThis image %s \n", m.imageURL, result)
}

func main() {
	// Load the .env file in the current directory
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize the model with default values

	// Create a new Bubble Tea program with the model
	p := tea.NewProgram(initialModel())

	// Start the program
	_, err = p.Run()
	if err != nil {
		fmt.Printf("Error starting Pixum Mixum: %v\n", err)
		os.Exit(1)
	}

}
