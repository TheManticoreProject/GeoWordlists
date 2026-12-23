
![](./.github/banner.png)

<p align="center">
      A tool to generate distance-sorted wordlists of city names from French postal codes or geographic coordinates.
      <br>
      <a href="https://github.com/TheManticoreProject/GeoWordlists/actions/workflows/release.yaml" title="Build"><img alt="Build and Release" src="https://github.com/TheManticoreProject/GeoWordlists/actions/workflows/release.yaml/badge.svg"></a>
      <img alt="GitHub release (latest by date)" src="https://img.shields.io/github/v/release/TheManticoreProject/GeoWordlists">
      <img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/TheManticoreProject/GeoWordlists">
      <a href="https://twitter.com/intent/follow?screen_name=podalirius_" title="Follow"><img src="https://img.shields.io/twitter/follow/podalirius_?label=Podalirius&style=social"></a>
      <a href="https://www.youtube.com/c/Podalirius_?sub_confirmation=1" title="Subscribe"><img alt="YouTube Channel Subscribers" src="https://img.shields.io/youtube/channel/subscribers/UCF_x5O7CSfr82AfNVTKOv_A?style=social"></a>
      <br>
</p>

## Features

- Search the bundled French postal dataset around a postal code or geographic coordinates.
- Set a search radius in kilometers, miles, or meters.
- Write unique city names to a plain-text file, closest first.
- Run on Windows, Linux, or macOS.

## Usage

```text
Usage: GeoWordlists [--debug] [--outputfile <string>] [--output-file <string>] [--max-passwords <int>] [--no-variant] [--postal-code <string>] [--coordinates <string>] [--kilometers <int>] [--miles <int>] [--meters <int>]


  Configuration:
    --debug         Show details about the search. (default: false)

  Output options:
    -o, --outputfile <string> Path to the plain-text wordlist. (default: "wordlist.txt")
    --output-file <string>    Alias for --outputfile. (default: "wordlist.txt")
    --max-passwords <int>     Maximum number of entries. Use 0 for no limit. (default: 0)
    --no-variant              Legacy flag. Output always contains city names only. (default: false)

  Search origin:
    -p, --postal-code <string> French postal code. (default: "")
    -c, --coordinates <string> Origin coordinates (latitude,longitude). (default: "")

  Search parameters:
    -k, --kilometers <int> Positive search radius in kilometers. (default: 0)
    -M, --miles <int>      Positive search radius in miles. (default: 0)
    -m, --meters <int>     Positive search radius in meters. (default: 0)
```

## Demonstration

Choose one origin and one positive integer radius. If multiple cities share a postal code, the tool uses the first match in the dataset. A successful search with no matches writes an empty file.

```bash
./GeoWordlists --postal-code 75001 --kilometers 17 --outputfile wordlist.txt
./GeoWordlists --coordinates 48.86255,2.336419 --meters 1000 --outputfile nearby.txt
```

## Contributing

Pull requests are welcome. Feel free to open an issue if you want to add other features.

## Credits

- [Remi GASCOU (Podalirius)](https://github.com/p0dalirius) for the creation of the python version [GeoWordlists](https://github.com/p0dalirius/GeoWordlists) project before creating it in Go in TheManticoreProject.

## License

[GNU General Public License, version 2](./LICENSE).
