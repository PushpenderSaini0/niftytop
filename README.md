# NiftyTop

- A terminal application for monitoring Nifty stock prices in real-time.
   - Use this as a base for other trading applications.
> This requires a [Kite API Key](https://kite.trade/docs/connect/v3/)

### Demo

![NiftyTop Demo](./demo/demo.gif)

### Ticks

- niftytop uses websockets to receive real-time market data, updated each second.
- change in color indicates price movement direction (up/down/unchanged) from the previous tick.

### Getting Started

1. Clone the repository:
   ```bash
   git clone https://github.com/PushpenderSaini0/niftytop.git
   cd niftytop
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Set your Environment Variables in the `.env` or hardcode in `main.go`
   ```bash
   export $(grep -v '^#' .env | xargs)
   ```

4. Build the application
   ```bash
   make build
   ```

5. Run the application
   ```bash
   make run
   ```

### Architecture Overview

NiftyTop is designed with a modular architecture, making it easy to extend and maintain. The main components are:

- **Data Fetching**: Uses the Kite API to fetch real-time market data.
- **WebSocket Connection**: Establishes a WebSocket connection for live updates.
- **Data Processing**: Processes and formats the data for display.
- **User Interface**: Renders the terminal UI using ANSI escape codes for colors and layout.
