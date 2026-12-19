use strict;
use warnings;
use Test::More;
use File::Spec;

my $script = File::Spec->catfile('script', 'httpstatus');

sub run {
    my @args = @_;
    open my $fh, '-|', $^X, $script, @args or die "cannot run $script: $!";
    my $out = do { local $/; <$fh> };
    close $fh;
    return $out;
}

is run('403'), "Forbidden\n", 'exact code';
is run('103'), "Early Hints; Checkpoint (unofficial)\n", 'code with multiple messages';
like run('40'), qr/^404 Not Found$/m, 'prefix match by code';
unlike run('40'), qr/^500 /m, 'prefix match excludes other classes';
is run('forbidden'), "403 Forbidden\n", 'keyword search is case-insensitive';
like run('nginx'), qr/^499 Token Required \(ArcGIS\); Client Closed Request \(nginx\)$/m,
    'keyword search looks at every message of a code';
like run(), qr/^200 OK$/m, 'list all';

done_testing;
