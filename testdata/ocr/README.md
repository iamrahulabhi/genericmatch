# OCR strip fixtures

These five original synthetic PNG illustrations use three fictional brand entries from the public demo catalogue. They contain no patient or prescription data. The manifest records the expected OCR query and the full brand chip for each image.

Run `npm --prefix web run ocr:check` from the repository root after installing the web dependencies. A sample counts as recognized when the local English OCR produces its expected brand and strength query.
