/**
 * makePdf builds a small, valid PDF with the given number of blank A4 pages,
 * the same way the Go tests' pdf(n) helper does (tests/feature/helpers_test.go):
 * the server counts pages with pdfcpu and checks a file by its bytes, so the
 * cross-reference table has to point at the right offsets.
 */
export function makePdf(pages: number): Buffer {
    let body = '%PDF-1.4\n';
    const offsets: number[] = [];
    const object = (content: string) => {
        offsets.push(Buffer.byteLength(body, 'latin1'));
        body += `${offsets.length} 0 obj\n${content}\nendobj\n`;
    };

    object('<< /Type /Catalog /Pages 2 0 R >>');
    const kids = Array.from({ length: pages }, (_, i) => `${i + 3} 0 R`).join(' ');
    object(`<< /Type /Pages /Kids [${kids}] /Count ${pages} >>`);
    for (let i = 0; i < pages; i++) {
        object('<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >>');
    }

    const xref = Buffer.byteLength(body, 'latin1');
    body += `xref\n0 ${offsets.length + 1}\n0000000000 65535 f \n`;
    for (const offset of offsets) {
        body += `${String(offset).padStart(10, '0')} 00000 n \n`;
    }
    body += `trailer\n<< /Size ${offsets.length + 1} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`;

    return Buffer.from(body, 'latin1');
}
