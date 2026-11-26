require "kramdown"
require "kramdown-parser-gfm"
Dir.glob(File.expand_path("../*.md", __dir__)).each do |path|
  source = File.read(path).sub(/\A---\s*\n.*?\n---\s*\n/m, "")
  expected = 0
  in_code = false
  source.each_line do |line|
    if line.match?(/^\s*(?:```|~~~)/)
      in_code = !in_code
      next
    end
    expected += 1 if !in_code && line.match?(/^\s*\|(?:\s*:?-+:?\s*\|)+\s*$/)
  end
  next if expected.zero?
  html = Kramdown::Document.new(source, input: "GFM", hard_wrap: false).to_html
  actual = html.scan(/<table(?:\s|>)/).length
  abort "#{path}: expected #{expected} tables, rendered #{actual}" unless actual == expected
  puts "[OK] #{File.basename(path)}: #{actual} tables"
end
