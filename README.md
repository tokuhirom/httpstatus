# httpstatus

Display information about HTTP status codes.

## Install

With [mise](https://mise.jdx.dev/):

    mise use -g github:tokuhirom/httpstatus

With Go:

    go install github.com/tokuhirom/httpstatus@latest

Or download a binary from [GitHub Releases](https://github.com/tokuhirom/httpstatus/releases).

## Usage

    # Show the message for a code
    % httpstatus 403
    Forbidden

    # Some codes have more than one meaning
    % httpstatus 499
    Token Required (ArcGIS); Client Closed Request (nginx)

    # List codes by prefix
    % httpstatus 40
    400 Bad Request
    401 Unauthorized
    402 Payment Required
    403 Forbidden
    404 Not Found
    405 Method Not Allowed
    406 Not Acceptable
    407 Proxy Authentication Required
    408 Request Timeout
    409 Conflict

    # Search messages (case-insensitive regexp)
    % httpstatus bad
    400 Bad Request
    502 Bad Gateway

    # List everything
    % httpstatus

## Release

Push a `v*` tag. GoReleaser builds binaries for linux, darwin and windows (amd64, arm64)
and uploads them to GitHub Releases.

    git tag v3.0.0
    git push origin v3.0.0

## History

Versions up to 2.0.0 were written in Perl and released to CPAN as App::httpstatus.

## License

Copyright (C) Tokuhiro Matsuno

This software is free software; you can redistribute it and/or modify
it under the same terms as Perl itself. See LICENSE.
