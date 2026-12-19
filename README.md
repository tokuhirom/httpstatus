[![Actions Status](https://github.com/tokuhirom/httpstatus/actions/workflows/test.yml/badge.svg?branch=master)](https://github.com/tokuhirom/httpstatus/actions?workflow=test)
# NAME

httpstatus - Display HTTP status code information

# SYNOPSIS

    # List 4xx status
    % httpstatus 4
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
    410 Gone
    411 Length Required
    412 Precondition Failed
    413 Request Entity Too Large
    414 Request-URI Too Large
    415 Unsupported Media Type
    416 Request Range Not Satisfiable
    417 Expectation Failed
    418 I'm a teapot
    419 Page Expired (Laravel Framework)
    420 Enhance Your Calm (Twitter); Method Failure (Spring Framework)
    421 Misdirected Request
    422 Unprocessable Entity
    423 Locked
    424 Failed Dependency
    425 No code
    426 Upgrade Required
    428 Precondition Required
    429 Too Many Requests
    430 Request Header Fields Too Large (Shopify)
    431 Request Header Fields Too Large
    440 Login Time-out (IIS)
    444 No Response (nginx)
    449 Retry with (IIS)
    450 Blocked by Windows Parental Controls (Microsoft)
    451 Unavailable For Legal Reasons; Redirect (IIS)
    460 Client Closed Connection Before Idle Timeout (AWS Elastic Load Balancer)
    463 Too Many IP Addresses in X-Forwarded-For (AWS Elastic Load Balancer)
    494 Request header too large (nginx)
    495 SSL Certificate Error (nginx)
    496 SSL Certificate Required (nginx)
    497 HTTP Request Sent to HTTPS Port (nginx)
    498 Invalid Token (ArcGIS)
    499 Token Required (ArcGIS); Client Closed Request (nginx)

    # List 40x status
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

    % httpstatus 500
    Internal Server Error

    % httpstatus 403
    Forbidden

    # Some codes have more than one meaning
    % httpstatus 499
    Token Required (ArcGIS); Client Closed Request (nginx)

    # grep status messages (case-insensitive)
    % httpstatus bad
    400 Bad Request
    502 Bad Gateway

    # And, display all messages
    % httpstatus
    ...

# DESCRIPTION

App::httpstatus is a simple application to display information about HTTP status code.

# AUTHOR

Tokuhiro Matsuno &lt;tokuhirom AAJKLFJEF@ GMAIL COM>

# SEE ALSO

# LICENSE

Copyright (C) Tokuhiro Matsuno

This library is free software; you can redistribute it and/or modify
it under the same terms as Perl itself.
