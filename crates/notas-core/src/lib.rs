use std::slice;
use std::str;

/// Summarize Markdown text. The same implementation is exposed to the API
/// executable and to the desktop UI through a small WebAssembly ABI.
pub fn analyze_markdown(markdown: &str) -> String {
    let words = markdown.split_whitespace().count();
    let mut diagrams = 0usize;
    let mut headings = 0usize;
    let mut inside_fence = false;

    for line in markdown.lines() {
        let line = line.trim_start();
        if let Some(language) = line.strip_prefix("```") {
            if inside_fence {
                inside_fence = false;
            } else {
                inside_fence = true;
                if matches!(language.trim(), "mermaid" | "chart" | "echarts") {
                    diagrams += 1;
                }
            }
        } else if !inside_fence && line.starts_with('#') {
            headings += 1;
        }
    }

    format!(
        "{{\"words\":{words},\"diagrams\":{diagrams},\"headings\":{headings}}}"
    )
}

#[unsafe(no_mangle)]
pub extern "C" fn notas_alloc(length: u32) -> *mut u8 {
    let bytes = vec![0u8; length as usize].into_boxed_slice();
    Box::into_raw(bytes) as *mut u8
}

#[unsafe(no_mangle)]
pub unsafe extern "C" fn notas_free(pointer: *mut u8, length: u32) {
    if !pointer.is_null() {
        let bytes = unsafe { slice::from_raw_parts_mut(pointer, length as usize) };
        unsafe { drop(Box::from_raw(bytes)); }
    }
}

#[unsafe(no_mangle)]
pub unsafe extern "C" fn notas_analyze(pointer: *const u8, length: u32) -> u64 {
    let input = if length == 0 {
        &[]
    } else {
        unsafe { slice::from_raw_parts(pointer, length as usize) }
    };
    let markdown = str::from_utf8(input).unwrap_or("");
    let output = analyze_markdown(markdown).into_bytes().into_boxed_slice();
    let output_length = output.len() as u32;
    let output_pointer = Box::into_raw(output) as *mut u8 as u32;
    ((output_pointer as u64) << 32) | output_length as u64
}
