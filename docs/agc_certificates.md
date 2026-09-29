# AGC product certificates

The AGC parser reads the `Сертификат` link from the product page. Its label, source URL, and downloaded file name are stored in `products_agc.attrs.certificate`, separately from the product pictures in `attrs.image`.

Downloaded PDF files are written to `agc.certificateDir`, for example `agc-certificates`. If this option is absent, the parser uses an `agc-certificates` directory next to `agc.imageDir`. Keep this directory on persistent storage shared by parser instances. The database stores certificate metadata, not PDF bytes. An absent certificate link leaves `attrs.certificate` empty.

For the example link, the parsed value is `{"number":"B.00484_24","src":"/upload/iblock/523/exa937p1c5j0d6kwhtg2rkulxx3qqo5d.pdf","file_name":"agc-certificates/<source-hash>.pdf"}`. `file_name` is set only after a valid PDF has been saved (or an existing valid file has been found). Failed downloads are retried on the next scrape. The downloader accepts authenticated AGC `/upload/` URLs on the configured host and limits a PDF to 20 MiB. Files are cached by source URL; replacing the contents at the same URL requires removing the cached file to fetch it again.

`media_assets` and the photo bank are image-only storage with image preview generation, so they are not used for these PDFs. The parsed AGC product detail exposes `attrs.certificate` metadata; the existing media asset HTTP routes do not serve certificate files.
