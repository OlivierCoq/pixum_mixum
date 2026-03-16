package main

import (
	"fmt"
	"os"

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

The model will also include methods to update the state based on user interactions and API responses.

ALL Charm Bubble Tea apps use these three main components:
1. Model: This is the state of your application. It holds all the data that your app needs to function.
2. Update: This is a function that takes a message (which can be a user input, an API response, etc.) and updates the model accordingly.
3. View: This is a function that takes the current state of the model and returns a string that represents what should be displayed in the terminal.s
*/

type model struct {
	imageURL     string
	hasTrees     bool
	errorMessage string
	isLoading    bool
}

func initialModel() model {
	return model{
		imageURL:     "",
		hasTrees:     false,
		errorMessage: "",
		isLoading:    false,
	}
}

// Functions required by Bubble Tea's `tea.Model` interface.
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

	return m, nil
}

// View
func (m model) View() string {
	// This function will return a string that represents the current state of the application.
	// It will be called every time the state changes, and it should return a string that can be printed to the terminal.

	if m.isLoading {
		return "Loading image and analyzing..."
	}

	if m.errorMessage != "" {
		return fmt.Sprintf("Error: %s", m.errorMessage)
	}

	if m.imageURL == "" {
		return "No image loaded. Press 'l' to load an image."
	}

	result := "does not have trees."
	if m.hasTrees {
		result = "has trees!"
	}

	return fmt.Sprintf("Image URL: %s\nThis image %s", m.imageURL, result)
}

func main() {
	// Initialize the model with default values

	// Create a new Bubble Tea program with the model
	p := tea.NewProgram(initialModel())

	// Start the program
	_, err := p.Run()
	if err != nil {
		fmt.Printf("Error starting Pixum Mixum: %v\n", err)
		os.Exit(1)
	}

}
