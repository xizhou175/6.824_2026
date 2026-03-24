/**
 * Convert VTT subtitle files to readable Markdown transcripts.
 * - Strips all inline word-level timestamps (<c> tags)
 * - Removes duplicate lines from subtitle scrolling
 * - Keeps a timestamp roughly every 5 minutes for navigation
 * - Merges text into natural flowing paragraphs
 */

const fs = require('fs');
const path = require('path');

const INPUT_DIR = path.join(__dirname);
const TIMESTAMP_INTERVAL_SECONDS = 300; // 5 minutes

function parseTimestampSeconds(tsStr) {
  const parts = tsStr.split(':');
  return parseInt(parts[0]) * 3600 + parseInt(parts[1]) * 60 + parseFloat(parts[2]);
}

function formatTimestamp(seconds) {
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  const s = Math.floor(seconds % 60);
  return `[${String(h).padStart(2,'0')}:${String(m).padStart(2,'0')}:${String(s).padStart(2,'0')}]`;
}

function cleanLine(line) {
  // Remove <c> and </c> tags
  line = line.replace(/<\/?c>/g, '');
  // Remove inline timestamps like <00:00:01.260>
  line = line.replace(/<\d{2}:\d{2}:\d{2}\.\d{3}>/g, '');
  // Clean up extra whitespace
  return line.replace(/\s+/g, ' ').trim();
}

function convertVttToMd(vttPath) {
  const content = fs.readFileSync(vttPath, 'utf-8');
  const blocks = content.split(/\n\n+/);
  
  const timestampPattern = /(\d{2}:\d{2}:\d{2}\.\d{3})\s*-->\s*(\d{2}:\d{2}:\d{2}\.\d{3})/;
  const cues = [];
  
  for (const block of blocks) {
    const lines = block.trim().split('\n');
    if (!lines.length) continue;
    
    let tsMatch = null;
    const textLines = [];
    
    for (const line of lines) {
      const m = line.match(timestampPattern);
      if (m) {
        tsMatch = m;
      } else if (line.trim() && !line.startsWith('WEBVTT') && !line.startsWith('Kind:') && !line.startsWith('Language:')) {
        const cleaned = cleanLine(line);
        if (cleaned) textLines.push(cleaned);
      }
    }
    
    if (tsMatch && textLines.length) {
      const startSeconds = parseTimestampSeconds(tsMatch[1]);
      // In the VTT scrolling format, the LAST line is the new content
      const newText = textLines[textLines.length - 1];
      cues.push({ seconds: startSeconds, text: newText });
    }
  }
  
  // Deduplicate consecutive identical text
  const deduped = [];
  let prevText = null;
  for (const cue of cues) {
    if (cue.text !== prevText) {
      deduped.push(cue);
      prevText = cue.text;
    }
  }
  
  // Extract title from filename
  let basename = path.basename(vttPath, path.extname(vttPath));
  if (basename.endsWith('.en')) basename = basename.slice(0, -3);
  const title = basename.replace(/\uff1a/g, ':'); // Fix fullwidth colon
  
  const mdLines = [];
  mdLines.push(`# ${title}\n`);
  mdLines.push(`*MIT 6.824: Distributed Systems*\n`);
  mdLines.push(`---\n`);
  
  let lastTsInserted = -TIMESTAMP_INTERVAL_SECONDS;
  let paragraph = [];
  
  for (const { seconds, text } of deduped) {
    if (seconds - lastTsInserted >= TIMESTAMP_INTERVAL_SECONDS) {
      if (paragraph.length) {
        mdLines.push(paragraph.join(' ') + '\n');
        paragraph = [];
      }
      mdLines.push(`\n**${formatTimestamp(seconds)}**\n`);
      lastTsInserted = seconds;
    }
    
    paragraph.push(text);
    
    // Break paragraphs when accumulated text gets long
    if (paragraph.join(' ').length > 500) {
      mdLines.push(paragraph.join(' ') + '\n');
      paragraph = [];
    }
  }
  
  if (paragraph.length) {
    mdLines.push(paragraph.join(' ') + '\n');
  }
  
  return { content: mdLines.join('\n'), segments: deduped.length };
}

// Main
const vttFiles = fs.readdirSync(INPUT_DIR)
  .filter(f => f.endsWith('.vtt'))
  .sort();

console.log(`Found ${vttFiles.length} VTT files to convert.\n`);

for (const file of vttFiles) {
  const vttPath = path.join(INPUT_DIR, file);
  let basename = path.basename(file, path.extname(file));
  if (basename.endsWith('.en')) basename = basename.slice(0, -3);
  const mdFilename = basename.replace(/\uff1a/g, ' -') + '.md';
  const mdPath = path.join(INPUT_DIR, mdFilename);
  
  const { content, segments } = convertVttToMd(vttPath);
  fs.writeFileSync(mdPath, content, 'utf-8');
  console.log(`✓ ${mdFilename} (${segments} text segments)`);
}

console.log(`\nDone! Converted ${vttFiles.length} files.`);
