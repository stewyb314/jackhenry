# jackhenry
Interview project for Jack Henry.

This project retrieves the forecast for a given latitude and longitude.

# Building and Running

The easiest way to run this project is to run this command at the repos' top level:

`make run`

This will build the project and start the server on port 8080.

To make calls against the server:

`curl localhost:8080/forecast?lat=<latitude>&long=<longitude>`

For example, to get Denver's weather:

`curl "localhost:8080/forecast?lat=39.7456&long=-97.0892"`

# TODOs
Per the instructions, I only spent about an hour on this project.  A few features I would add to make this production ready:

* Test cases: I would write test cases to validate the code
* Configurable: Rather than hard coding the listening port and the weather API URL I would use confg file/environment variables
* Middleware: I would add a request ID to the log object to allow correlating requests across log entries
* OpenAPI: I would document the api using OpenAPI, as this makes life so much easier for API consumers
