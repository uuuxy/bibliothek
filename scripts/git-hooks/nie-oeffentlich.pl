#!/usr/bin/perl
# Hält an, wenn hinzugefügte Zeilen, Dateinamen oder Nachrichten ein Wort tragen, das nie
# öffentlich stehen darf. Die Liste liegt außerhalb des Repositorys (.git/info/nie-oeffentlich),
# sonst stünden die Wörter in ihr. Gemeldet wird die Nummer des Eintrags, nicht das Wort: Die
# Ausgabe landet in Protokollen.
#
#   … | nie-oeffentlich.pl diff ORT    hinzugefügte Zeilen eines Diffs (-U0)
#   … | nie-oeffentlich.pl text ORT    jede Zeile (Nachricht, Dateinamen, Zweigname)
#
# Die Liste: ein Eintrag je Zeile, # leitet einen Kommentar ein. Ein Eintrag gilt als ganzes Wort,
# mit ~ davor auch als Teil eines Worts; ein Leerzeichen darin steht auch für . _ - und Umbruch.
# Groß- und Kleinschreibung zählen nicht.
use strict;
use warnings;
use utf8;
use Encode qw(decode);
use Unicode::Normalize qw(NFC);
binmode STDERR, ':encoding(UTF-8)';

my ($art, $ort) = @ARGV;
sub abbruch { print STDERR "✗ Wortliste: $_[0]\n"; exit 2 }
abbruch('Aufruf mit diff oder text und einem Ort') unless defined $ort && $art =~ /^(?:diff|text)$/;
$ort = decode('UTF-8', $ort);

chomp(my $git = `git rev-parse --git-common-dir`);
abbruch('kein Git-Verzeichnis') if $? != 0 || $git eq '';
my $liste = "$git/info/nie-oeffentlich";
my @muster;
if (-e $liste) {
	open my $f, '<:raw', $liste or abbruch("$liste ist nicht lesbar");
	while (my $z = <$f>) {
		$z = NFC(decode('UTF-8', $z));
		$z =~ s/^\x{FEFF}//;
		$z =~ s/^\s+|\s+$//g;
		next if $z eq '' || $z =~ /^#/;
		my $teil = $z =~ s/^~\s*//;
		next if $z eq '';
		my $m = join '[\s._\-]+', map { quotemeta } split /\s+/, $z;
		$m = "(?<![\\p{L}\\p{N}])$m(?![\\p{L}\\p{N}])" unless $teil;
		push @muster, [$., qr/$m/i, $z =~ /\s/];
	}
}
if (!@muster) {
	print STDERR "! Wortliste fehlt oder ist leer ($liste): Namen sind ungeprüft.\n";
	exit 0;
}

my $fund = 0;
sub pruefe {
	my ($text, $stelle, $nur_mehrteilige) = @_;
	$text = NFC(decode('UTF-8', $text));
	for my $m (@muster) {
		next if $nur_mehrteilige && !$m->[2];
		next unless $text =~ $m->[1];
		print STDERR "✗ Das darf nicht öffentlich stehen (Zeile der Wortliste, nicht das Wort):\n" unless $fund;
		$fund = 1;
		print STDERR "    $ort, $stelle: Zeile $m->[0]\n";
	}
}

# Ein Name kann über den Zeilenumbruch laufen: Nachrichten und zusammenhängende neue Zeilen
# werden deshalb auch als Ganzes gegen die mehrteiligen Einträge gehalten.
my $block = '';
if ($art eq 'text') {
	while (my $z = <STDIN>) {
		last if $z =~ /^.{0,3}-{24} >8 -{24}/;    # ab hier zeigt git commit -v den Diff
		pruefe($z, "Zeile $.");
		$block .= $z;
	}
	pruefe($block, 'über mehrere Zeilen', 1);
} else {
	my ($datei, $nr, $alt, $neu) = ('?', 0, 0, 0);
	while (my $z = <STDIN>) {
		if ($alt > 0 || $neu > 0) {               # im Abschnitt: die Zahlen im Kopf sagen, wie lange
			if ($z =~ /^\+/ && $neu > 0) {
				pruefe(substr($z, 1), "$datei:$nr");
				$block .= substr($z, 1);
				$nr++;
				$neu--;
				if ($neu == 0) { pruefe($block, "$datei, über mehrere Zeilen bis $nr", 1); $block = '' }
			}
			elsif ($z =~ /^-/ && $alt > 0) { $alt-- }
			elsif ($z =~ /^ /) { $alt--; $neu--; $nr++ }
			elsif ($z !~ /^\\/) { abbruch('der Diff ist nicht lesbar') }
		} elsif ($z =~ /^\+\+\+ (?:b\/)?(.*)/) { $datei = decode('UTF-8', $1) }
		elsif ($z =~ /^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@/) {
			($alt, $nr, $neu) = (defined $1 ? $1 : 1, $2, defined $3 ? $3 : 1);
		}
	}
	abbruch('der Diff bricht ab') if $alt > 0 || $neu > 0;
}
exit $fund;
