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

There is a release Github action which is triggered on tag push. It uses `wails build` command to create binaries for Linux, Mac and windows. You can trigger it by doing the following:

1. Create a new tag locally. It must begin with a `v`

```bash
git tag v1.0.0
```

2. Push tag

```bash
git push --tags
```

3. Verify that a new action has been kicked off. Once complete we should have 3 new binaries associated with a GitHub release.

Note: you can use the following tool to help test actions locally: [act](https://github.com/nektos/act)

### Notes for final README/docs
- Designed for org repos, setup PAT token for the org and make sure members READ permission is set.
- Should add GIF/animation of the tool in action to top of readme
- Helpful linux tool for checking keychain/keyring `secret-tool lookup service SERVICE_NAME username USER`

### Future additions
- Uncomment MacOS build step from release workflow - need to ensure .app is handled
- Ability to change the 'LAST_DEPLOYED_VERSION' variable name - useful as a repo is likely to deploy to multiple envs, and we can define which we want to use per deployment e.g. a variable for dev, staging, prod etc.
- Ability to save deployments - save user from typing in each time!
- Harden token handling - avoid holding token in Vue state if possible, move to Go side? (alternativaly could just access keychain/keyring each time its needed)
- Ability to specify a commit hash rather than just a git tag!
- Use wails logger rather than simple prints - https://wails.io/docs/next/reference/runtime/log/
- UX improvement - select multiple repos without leaving modal, auto focus on modal open, and exclude repos already selected
- Make CLI option - move Go repo code into one package to reuse across CLI and desktop 
- Ability to customise whats important i.e. what information/fields to extract from commits messages (rather than default commitizen field names)
- Safety warning that alerts user if a particular repo's commits do not follow your expected shape e.g. don't have required fields that you configure ('Closes', 'Breaking change' etc.)
- Ability to configure deployment report - how the info is displayed, could compliment custom fields to extract
- Dark and light theme toggle
