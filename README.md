# Left2Deploy

A simple utility to surface important information for a given deployment. Specific commit information is picked and aggregated between the last deployed version and the target version across one or more repositories. It relies on the commit messages containing some what structured information that may be relevant to you such as; Jira ticket IDs or additional deployment steps.

By default it will target default values used by the release management tool commitizen. In the future the aim is allow users to configure what information from the commit is important to them. This is especially important if you have custom implementations.

## Installation

TODO: info for manual build or download built executable

## Usage

TODO: steps for tokens setup, preparing deployment, checking results, customisation/configurability

## Development

### Live Development

To run in live development mode, run `wails dev` in the project directory. This will run a Vite development
server that will provide very fast hot reload of your frontend changes. If you want to develop in a browser
and have access to your Go methods, there is also a dev server that runs on http://localhost:34115. Connect
to this in your browser, and you can call your Go code from devtools.

### Building

To build a redistributable, production mode package, use `wails build`.

### Notes for final write up
- Designed for org repos, setup PAT token for the org and make sure members READ permission is set.
- Should add GIF/animation of the tool in action to top of readme

### Future additions
- Make CLI option - move Go repo code into one package to reuse across CLI and desktop 
- UX improvement - select multiple repos without leaving modal
- Ability to customise whats important i.e. what information to extract from commits messages (rather than default commitizen field names)
- Safety warning that alerts user if a particular repo's commits do not follow your expected shape e.g. don't have required fields that you configure ('Closes', 'Breaking change' etc.)
- Access token should be stored in keyring
