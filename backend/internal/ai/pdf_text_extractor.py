"""Text-only PDF extraction subprocess. File bytes enter through stdin."""

import io
import json
import logging
import os
import sys
import unicodedata

try:
    import pypdf
    from pypdf import PdfReader, apply_configuration
except ImportError:
    sys.exit(10)

if pypdf.__version__ != "7.3.1":
    sys.exit(10)

if os.name != "nt":
    import resource

    resource.setrlimit(resource.RLIMIT_AS, (256 << 20, 256 << 20))

logging.disable(logging.CRITICAL)
max_text = 64 << 10
max_file = 10 << 20
max_stream = 8 << 20

try:
    data = sys.stdin.buffer.read(max_file + 1)
    if len(data) > max_file:
        sys.exit(12)
    with apply_configuration(
        maximum_declared_stream_length=max_stream,
        array_based_stream_maximum_output_length=max_stream,
        zlib_maximum_output_length=max_stream,
        lzw_maximum_output_length=max_stream,
        run_length_maximum_output_length=max_stream,
        jbig2_maximum_output_length=max_stream,
        brotli_maximum_output_length=max_stream,
        stream_decoding_work_maximum_length=2 * max_stream,
        stream_parsing_work_maximum_count=100_000,
        xform_maximum_invocations_per_extraction=64,
        page_tree_maximum_entries=512,
        page_tree_maximum_page_entries=4096,
    ):
        reader = PdfReader(io.BytesIO(data), strict=True, xref_stream_maximum_entries=50_000)
        if reader.is_encrypted:
            sys.exit(11)
        root = reader.root_object
        # The importer handles static documents. It never opens annotations,
        # actions, associated files, forms, or destinations.
        if any(key in root for key in ("/OpenAction", "/AA", "/AcroForm", "/AF", "/Collection")):
            sys.exit(11)
        names = root.get("/Names")
        if names is not None and any(key in names.get_object() for key in ("/JavaScript", "/EmbeddedFiles")):
            sys.exit(11)
        if len(reader.pages) > 100:
            sys.exit(12)
        pages = []
        total = 0
        for page in reader.pages:
            if any(key in page for key in ("/Annots", "/AA", "/AF")):
                sys.exit(11)
            text = unicodedata.normalize("NFC", page.extract_text()).replace("\r\n", "\n").replace("\r", "\n")
            total += len(text.encode("utf-8"))
            if total > max_text:
                sys.exit(12)
            pages.append(text)
        sys.stdout.write(json.dumps(pages))
except (MemoryError, RecursionError):
    sys.exit(12)
except Exception:
    sys.exit(11)
