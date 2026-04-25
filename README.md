# dna-helix-terminal

`dna-helix-terminal` renders a terminal animation of a B-DNA double helix from a FASTA sequence. It can read plain FASTA and gzip-compressed FASTA files, so large reference genomes can stay outside the repository.

![dna-helix-terminal preview](docs/dna-helix.png)

The current public interface is the command-line interface. Treat the flags below as the stable surface area for now; the Go package internals are intentionally kept as implementation details.

## Requirements

- Go 1.25 or later
- A terminal that can display Unicode Braille characters and color

## Quick Start

Run with the bundled small sample:

```sh
go run .
```

![default animation preview](docs/demo.gif)

Run with asymmetric major/minor groove geometry:

```sh
go run . -groove
```

![groove animation preview](docs/grooves.gif)

Run with a local FASTA or FASTA.gz file:

```sh
go run . -fasta path/to/genomic.fna.gz -record NC_000001.11 -offset 1000000
```

Press `q`, `Esc`, or `Ctrl-C` to quit.

## CLI

```text
-fasta    path to a FASTA or FASTA.gz file
-record   FASTA record header substring to use; empty uses the first record
-offset   0-based base offset inside the selected FASTA record
-window   number of bases to read from the selected FASTA record
-groove   show asymmetric major/minor groove geometry
-animate  scroll along the DNA sequence
-frames   number of frames before exiting; 0 runs until q/esc/ctrl-c
```

Examples:

```sh
# Render a static frame and exit.
go run . -animate=false -frames 1

# Read a specific window from a compressed reference genome.
go run . -fasta GCF_000001405.40_GRCh38.p14_genomic.fna.gz -record NC_000001.11 -offset 1000000 -window 20000
```

## Data Files

Large genome files are intentionally not committed to this repository. Keep them locally and pass the path with `-fasta`.

You can download the GRCh38 reference genome from NCBI:

```sh
curl -L -o GCF_000001405.40_GRCh38.p14_genomic.fna.gz \
  https://ftp.ncbi.nlm.nih.gov/genomes/all/GCF/000/001/405/GCF_000001405.40_GRCh38.p14/GCF_000001405.40_GRCh38.p14_genomic.fna.gz
```

Then run it from the repository root:

```sh
go run . -fasta GCF_000001405.40_GRCh38.p14_genomic.fna.gz -record NC_000001.11
```

The `.gitignore` excludes common FASTA file extensions by default while keeping the small files under `testdata/` for tests and demos.

## Design Notes

- The renderer models B-DNA as 10.5 base pairs per turn, 0.34 nm rise per base pair, and 2.0 nm helix diameter.
- FASTA parsing streams through the selected record and keeps only the requested sequence window in memory.
- Bases are colored by nucleotide, and each visible base is paired with its complement.
- `-groove` switches from opposite strands to asymmetric major/minor groove geometry.

## Development

Run checks before publishing changes:

```sh
gofmt -w .
go test ./...
go vet ./...
```

## License

MIT
