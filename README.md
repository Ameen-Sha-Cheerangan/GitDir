<div align="center">
  <h1>GitDir</h1>
  <p><b>A CLI tool to download specific directories and files from GitHub, GitLab and Bitbucket repositories.</b></p>
  
  <p>
    <a href="https://github.com/Ameen-Sha-Cheerangan/GitDir/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/Ameen-Sha-Cheerangan/GitDir" /></a>
    <a href="https://github.com/Ameen-Sha-Cheerangan/GitDir/actions/workflows/release.yml"><img alt="Build Status" src="https://img.shields.io/github/actions/workflow/status/Ameen-Sha-Cheerangan/GitDir/release.yml" /></a>
    <a href="https://go.dev/"><img alt="Go Version" src="https://img.shields.io/github/go-mod/go-version/Ameen-Sha-Cheerangan/GitDir" /></a>
    <a href="https://github.com/Ameen-Sha-Cheerangan/GitDir/blob/main/LICENSE"><img alt="License" src="https://img.shields.io/github/license/Ameen-Sha-Cheerangan/GitDir" /></a>
  </p>
</div>

<br />

`gitdir` is a Go-based CLI tool that allows you to download specific directories and files from Git repositories without cloning the entire project. It uses Git's internal `sparse-checkout` and `--filter=blob:none` functionality to minimize bandwidth and storage usage by only fetching the files you request.

## Features

- **Efficient**: Uses Git's `sparse-checkout` feature under the hood.
- **Simple to Install**: A single compiled Go binary. The only thing it needs is [Git](https://git-scm.com/downloads).
- **Any Ref**: Works with branches (including names with slashes), tags and full commit SHAs.
- **Multiple Hosts**: Supports GitHub, GitLab and Bitbucket, plus self-hosted GitHub Enterprise and GitLab.
- **Cross-Platform**: Supports Linux, macOS, and Windows.
- **Clear Feedback**: Provides direct terminal output and error handling during downloads.

## 📦 Installation

`gitdir` requires [Git](https://git-scm.com/downloads) to be installed.

### APT (Debian/Ubuntu)
```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://Ameen-Sha-Cheerangan.github.io/GitDir/gitdir.gpg | sudo tee /etc/apt/keyrings/gitdir.gpg > /dev/null
echo 'deb [signed-by=/etc/apt/keyrings/gitdir.gpg] https://Ameen-Sha-Cheerangan.github.io/GitDir/ /' | sudo tee /etc/apt/sources.list.d/gitdir.list
sudo apt update && sudo apt install gitdir
```
> If you installed an older version and see `Conflicting values set for option Trusted`, run `sudo rm /etc/apt/sources.list.d/gitdir.sources` and try again.

### Homebrew (macOS & Linux)
> **⚠️ Important:** Because this is a third-party tap, Homebrew requires you to explicitly trust the repository before installing. *(Note: If this tool gains enough users, I will try submitting it to the official Homebrew Core so this extra step won't be necessary! )*

```bash
brew tap Ameen-Sha-Cheerangan/homebrew-tap
brew trust Ameen-Sha-Cheerangan/tap
brew update && brew install gitdir
```

### Go Install
If you have Go installed, you can build from source:
```bash
go install github.com/Ameen-Sha-Cheerangan/GitDir@latest
mv ~/go/bin/GitDir ~/go/bin/gitdir
```

### Manual Download
Grab the latest release for your OS from the [Releases Page](https://github.com/Ameen-Sha-Cheerangan/GitDir/releases/latest).

## 🚀 Usage

Simply pass the URL of the directory you want to download, as copied from your browser:

```bash
gitdir https://github.com/owner/repo/tree/main/path/to/directory
```

It also works with single files, whole repositories, and several URLs at once:

```bash
gitdir https://github.com/owner/repo/blob/main/config.yml
gitdir https://github.com/owner/repo
gitdir https://github.com/owner/repo/tree/main/docs https://github.com/owner/repo/tree/main/examples -o out
```

**Options:**
- `-o, --output <path>`: Where to save the download. Defaults to the name of the directory or file. With several URLs, this is the directory they are all placed in.
- `-f, --force`: Write into a destination that already exists. Files with the same name are overwritten; other files are kept.
- `-q, --quiet`: Only print errors.
- `-v, --version`: Print the version.

Set `NO_COLOR=1` to turn off colors.

### Private repositories

`gitdir` uses the login that Git already has on your computer. If `git clone https://...` works for a private repository, `gitdir` works for it too.

For GitHub, the easiest way to log in is the [GitHub CLI](https://cli.github.com). You only need to do this once:

```bash
gh auth login
gh auth setup-git
```

Then use `gitdir` as usual:

```bash
gitdir https://github.com/your-company/private-repo/tree/main/docs
```

For other hosts, set up a [Git credential helper](https://git-scm.com/doc/credential-helpers). `gitdir` never sees or stores your password or token itself.

## 🤝 Contributing

Patches, bug reports, and feature requests are always welcome! Feel free to open an issue or a pull request on this repository.

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.
