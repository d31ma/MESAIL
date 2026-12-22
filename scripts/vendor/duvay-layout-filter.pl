#!/usr/bin/env perl
use strict;
use warnings;

sub main {
  my %allowed = read_allowed(shift @ARGV);
  my $css = do { local $/; <STDIN> };
  $css =~ s{/\*.*?\*/}{}gs;
  $css =~ s{\@import[^;]*;}{}g;
  print filter_rules($css, \%allowed);
}

sub read_allowed {
  my ($path) = @_;
  open my $list, '<', $path or die "duvay-layout-filter: cannot read $path\n";
  return map { $_ => 1 } grep { length } map { s/\s+$//r } <$list>;
}

sub filter_rules {
  my ($text, $allowed) = @_;
  my $result = '';
  while ($text =~ /\G\s*([^{}]+?)\s*\{/gc) {
    my $prelude = $1;
    my $body = read_body(\$text);
    $result .= keep_rule($prelude, $body, $allowed);
  }
  return $result;
}

sub read_body {
  my ($text_ref) = @_;
  my $start = pos($$text_ref);
  my $depth = 1;
  my $index = $start;
  while ($depth > 0) {
    die "duvay-layout-filter: unbalanced braces\n" if $index >= length($$text_ref);
    my $character = substr($$text_ref, $index, 1);
    $depth += 1 if $character eq '{';
    $depth -= 1 if $character eq '}';
    $index += 1;
  }
  pos($$text_ref) = $index;
  return substr($$text_ref, $start, $index - $start - 1);
}

sub keep_rule {
  my ($prelude, $body, $allowed) = @_;
  return keep_group($prelude, $body, $allowed) if $prelude =~ /^\@media\b/;
  return keep_style_rule($prelude, $body, $allowed);
}

sub keep_group {
  my ($prelude, $body, $allowed) = @_;
  my $inner = filter_rules($body, $allowed);
  return '' if $inner eq '';
  return "$prelude {\n$inner}\n";
}

sub keep_style_rule {
  my ($prelude, $body, $allowed) = @_;
  return '' unless $prelude =~ /^\.([\w-]+)$/ && $allowed->{$1};
  return "$prelude {$body}\n";
}

main();
