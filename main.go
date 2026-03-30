package main

import (
	"encoding/json"
	"fmt"

	"io"
	"log"
	"net/http"
	"net/url"
	"os"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/joho/godotenv"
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
	spinner      spinner.Model
}

type imageLoadedMsg struct {
	imageURL     string
	hasTrees     bool
	errorMessage string
}

func initialModel() model {

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{
		imageURL:     "",
		hasTrees:     false,
		errorMessage: "",
		isLoading:    false,
		index:        229,
		spinner:      s,
	}
}

// Grab image from the Picsum API, send it to the Imagga API, and update the model with the results.
func (m model) loadImage() tea.Cmd {
	index := m.index

	return func() tea.Msg {

		// Picsum API call:
		picsumEndpoint := "https://picsum.photos/id/" + fmt.Sprint(index) + "/info"
		pu, err := url.Parse(picsumEndpoint)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error parsing Picsum URL: %v", err)}
		}

		client := &http.Client{}
		resp, err := client.Do(&http.Request{
			Method: http.MethodGet,
			URL:    pu,
		})
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error requesting Picsum API: %v", err)}
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error reading Picsum response: %v", err)}
		}

		// typing out the response struct for Picsum API
		var picsumResponse struct {
			ID          string `json:"id"`
			Author      string `json:"author"`
			DownloadURL string `json:"download_url"`
			URL         string `json:"url"`
			Height      int    `json:"height"`
			Width       int    `json:"width"`
		}

		if err := json.Unmarshal(body, &picsumResponse); err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error unmarshalling Picsum response: %v", err)}
		}

		imageURL := picsumResponse.DownloadURL
		endpoint := os.Getenv("IMAGGA_ENDPOINT") + "/v3/tags"
		u, err := url.Parse(endpoint)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error parsing Imagga URL: %v", err)}
		}

		// Imagga API call:
		q := u.Query()
		q.Set("image_url", imageURL)
		q.Set("model", "light")
		q.Set("include_caption", "true")
		u.RawQuery = q.Encode()

		req, err := http.NewRequest(http.MethodGet, u.String(), nil)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error creating Imagga request: %v", err)}
		}

		req.SetBasicAuth(os.Getenv("IMAGGA_API_KEY"), os.Getenv("IMAGGA_API_SECRET"))

		resp, err = client.Do(req)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error requesting Imagga API: %v", err)}
		}
		defer resp.Body.Close()

		body, err = io.ReadAll(resp.Body)
		if err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error reading Imagga response: %v", err)}
		}

		// typing out the response struct for Imagga API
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

		if err := json.Unmarshal(body, &imaggaResponse); err != nil {
			return imageLoadedMsg{errorMessage: fmt.Sprintf("Error unmarshalling Imagga response: %v", err)}
		}

		hasTrees := false
		acceptableTags := []string{"tree", "trees", "forest", "woods", "nature", "plant", "plants", "leaf", "leaves"}
		acceptableObjects := []string{"tree", "trees", "forest", "woods", "nature", "plant", "plants", "leaf", "leaves"}
		acceptableScene := []string{"nature", "outdoor", "landscape", "park", "garden", "forest", "woods", "foggy forest", "tree", "trees"}

		for _, tag := range imaggaResponse.Result.Tags.Extended {
			for _, acceptableTag := range acceptableTags {
				if tag == acceptableTag {
					hasTrees = true
					break
				}
			}
			if hasTrees {
				break
			}
		}

		if !hasTrees {
			for _, object := range imaggaResponse.Result.Tags.Objects {
				for _, acceptableObject := range acceptableObjects {
					if object == acceptableObject {
						hasTrees = true
						break
					}
				}
				if hasTrees {
					break
				}
			}
		}

		if !hasTrees {
			for _, scene := range imaggaResponse.Result.Tags.Scene {
				for _, acceptableSceneValue := range acceptableScene {
					if scene == acceptableSceneValue {
						hasTrees = true
						break
					}
				}
				if hasTrees {
					break
				}
			}
		}

		return imageLoadedMsg{
			imageURL: imageURL,
			hasTrees: hasTrees,
		}
	}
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

// Update
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// This function will handle all the messages that are sent to the application.
	// It will update the state of the model based on the message received, and then return the updated model and any commands that need to be run.

	// For example, if we receive a message that indicates the user wants to load a new image, we would update the imageURL in the model and set isLoading to true while we fetch the image and analyze it.

	// This is where we would also handle any messages that come back from our API calls, such as the result of the image recognition or any error messages.

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "l":
			if m.isLoading {
				return m, nil
			}
			m.isLoading = true
			m.errorMessage = ""
			// fmt.Printf("Loading image with index: %d\n", m.index)
			return m, tea.Batch(m.spinner.Tick, m.loadImage())
		case "right":
			if m.isLoading {
				return m, nil
			}
			m.isLoading = true
			m.errorMessage = ""
			return m, tea.Batch(m.spinner.Tick, m.loadImage())
		case "left":
			if m.isLoading {
				return m, nil
			}
			if m.index > 0 {
				m.index--
			}
			m.isLoading = true
			m.errorMessage = ""
			return m, tea.Batch(m.spinner.Tick, m.loadImage())
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	case spinner.TickMsg:
		if !m.isLoading {
			return m, nil
		}
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case imageLoadedMsg:
		m.isLoading = false
		m.errorMessage = msg.errorMessage
		if msg.errorMessage == "" {
			m.imageURL = msg.imageURL
			m.hasTrees = msg.hasTrees
			m.index++
		}
		return m, nil
	}

	return m, nil
}

// View
func (m model) View() tea.View {
	// This function will return a string that represents the current state of the application.
	// It will be called every time the state changes, and it should return a string that can be printed to the terminal.

	v := "\n\n 🌳🌳🌳 Inshallah, we will find the trees!! 🌳🌳🌳\n\nPress 'l' to load an image, 'right' to go to the next image, 'left' to go to the previous image, and 'q' to quit.\n\n"
	// v += fmt.Sprintf("Current image index: %d\n", m.index)

	if m.isLoading {
		// fmt.Println("Loading image and analyzing...\n")
		v += m.spinner.View() + " Loading image " + fmt.Sprintf("%d", m.index) + " and analyzing...\n"
		return tea.NewView(v)
	}

	if m.errorMessage != "" {
		v += fmt.Sprintf("Error: %s\n", m.errorMessage)
	}

	if m.imageURL == "" {
		return tea.NewView(v + "No image loaded. Press 'l' to load an image. \n")
	}

	if m.hasTrees {
		v += fmt.Sprintf("Image %d has trees! 🌲 \n", m.index-1)
	} else {
		v += fmt.Sprintf("Image %d does not have trees. 🥀 \n", m.index-1)
	}

	// return fmt.Sprintf("Image URL: %s\nThis image %s \n", m.imageURL, result)
	return tea.NewView(v)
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
