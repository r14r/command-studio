require "yaml"
require "cgi"

root = File.expand_path("..", __dir__)
Dir.glob(File.join(root, "*.md")).sort.each do |path|
  raw = File.read(path)
  match = raw.match(/\A---\s*\n(.*?)\n---\s*\n/m)
  next unless match
  metadata = YAML.safe_load(match[1]) || {}
  source = raw[match.end(0)..]
  expected = 0
  fence = nil
  source.each_line do |line|
    if (marker = line.match(/^\s*(`{3,}|~{3,})/))
      token = marker[1]
      if fence.nil?
        fence = token
      elsif token[0] == fence[0] && token.length >= fence.length
        fence = nil
      end
      next
    end
    expected += 1 if !fence && line.match?(/^\s*\|(?:\s*:?-+:?\s*\|)+\s*$/)
  end
  next if expected.zero?
  permalink = metadata.fetch("permalink").sub(%r{\A/+}, "")
  output = File.join(root, "_site", permalink, "index.html")
  abort "#{path}: missing generated page #{output}" unless File.file?(output)
  html = File.read(output)
  # Minimal Mistakes wraps rendered Markdown in section.page__content.
  content = html.match(/<section\b[^>]*class=["'][^"']*\bpage__content\b[^"']*["'][^>]*>(.*?)<\/section>/m)
  abort "#{path}: missing page content in #{output}" unless content
  actual = content[1].scan(/<table(?:\s|>)/i).length
  abort "#{path}: expected #{expected} tables, rendered #{actual}" unless actual == expected
  puts "[OK] #{File.basename(path)}: #{actual} tables"
end
