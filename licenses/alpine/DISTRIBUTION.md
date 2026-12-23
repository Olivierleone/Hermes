# Alpine distribution record

Application release: Hermes v0.7.0
Application commit: 5e503c84986f83831f52ab700bd4294b3ce69da6
Architectures: linux/amd64 and linux/arm64

## Public source archives

Original runtime package sources:
https://github.com/Olivierleone/Hermes/releases/download/v0.7.0/Hermes-v0.7.0-alpine-source.tar.gz

SHA256:
2CD7632EFC9C0CC343906B668F278F0676A2640470587D1BCE62E986C1597AC9

Supplemental static dependency sources:
https://github.com/Olivierleone/Hermes/releases/download/v0.7.0/Hermes-v0.7.0-alpine-supplement.tar.gz

SHA256:
8C94DAA69B13D8F5DA8D7219D76558C3ED9867497602E7141494C35A093DDBC2

Updated apk-tools 3.0.15-r0 and libapk corresponding sources:
https://github.com/Olivierleone/Hermes/releases/download/v0.7.0/Hermes-v0.7.0-alpine-apk-update.tar.gz

SHA256:
9E70B3B95D91FA12FFCAAA5F65498652229378EE95D99340778F8CDA9080E600

Source revision: 1ab06b81452f9ddca1beed16552c2244afe2fac1

All three public downloads were checksum-verified.
The original apk-tools 3.0.14-r0 sources are retained.
The updated package versions apply to both architectures.

## Supplemental dependencies

- utmps 0.1.3.4-r1 (ISC)
- skalibs 2.16.0.0-r0 (ISC)

Source revisions and upstream license notices are preserved.
The selected versions predate the recorded BusyBox build.

## Limitations

The upstream BusyBox 1.38.0-r13 build logs confirm that both
architectures installed utmps-static 0.1.3.4-r1 and
skalibs-static 2.16.0.0-r0 and used static linker flags
for utmps and skalibs.

These versions match the supplemental source archive.
Original upstream build logs are preserved under provenance/.

- x86_64: https://build.alpinelinux.org/buildlogs/build-3-25-x86_64/main/busybox/busybox-1.38.0-r13.log
  SHA256: 6F923984F877D4346527B704FC1218E10644F10B1F42A0FF86A1C54540A969D4
- aarch64: https://build.alpinelinux.org/buildlogs/build-3-25-aarch64/main/busybox/busybox-1.38.0-r13.log
  SHA256: 8B672CDD7625B122792B1A3D64C27E45B290756DE74EF2DA410C85B7878F91AC

This establishes upstream build dependency versions, not
independent binary reproducibility or legal certification.

Alpine release data and public key recipes declare MIT.
Separate copyright statements were not identified.

The collected notices and source archives do not constitute
a legal certification of distribution compliance.

Registry publication was approved and completed for:
ghcr.io/olivierleone/hermes:v0.7.0-r1

Published OCI index digest:
sha256:296d53247b04cf50a63165384d817ac08316a31e1df89b1812ca179d56a4b7ec

Anonymous registry access, both architecture manifests,
SBOM and provenance availability were verified.
The documented licensing limitations remain applicable.
The original v0.7.0 application tag remains unchanged.
