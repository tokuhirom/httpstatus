package main

// Status is an HTTP status code and the meanings attached to it.
// Some codes are used by several vendors, so a code can have more than one message.
type Status struct {
	Code     int
	Messages []string
}

// statuses is sorted by Code.
//
// Taken from https://metacpan.org/source/GAAS/HTTP-Message-6.06/lib/HTTP/Status.pm
// and https://en.wikipedia.org/wiki/List_of_HTTP_status_codes
var statuses = []Status{
	{100, []string{"Continue"}},
	{101, []string{"Switching Protocols"}},
	{102, []string{"Processing"}}, // RFC 2518 (WebDAV)
	{103, []string{
		"Early Hints",             // RFC 8297
		"Checkpoint (unofficial)", // unofficial
	}},
	{200, []string{"OK"}},
	{201, []string{"Created"}},
	{202, []string{"Accepted"}},
	{203, []string{"Non-Authoritative Information"}},
	{204, []string{"No Content"}},
	{205, []string{"Reset Content"}},
	{206, []string{"Partial Content"}},
	{207, []string{"Multi-Status"}},                     // RFC 2518 (WebDAV)
	{208, []string{"Already Reported"}},                 // RFC 5842
	{218, []string{"This is fine (Apache Web Server)"}}, // unofficial
	{226, []string{"IM Used"}},                          // RFC 3229 (Delta encoding)
	{300, []string{"Multiple Choices"}},
	{301, []string{"Moved Permanently"}},
	{302, []string{"Found"}},
	{303, []string{"See Other"}},
	{304, []string{"Not Modified"}},
	{305, []string{"Use Proxy"}},
	{306, []string{"Switch Proxy"}}, // no longer used.
	{307, []string{"Temporary Redirect"}},
	{308, []string{"Permanent Redirect"}}, // RFC 7538
	{400, []string{"Bad Request"}},
	{401, []string{"Unauthorized"}},
	{402, []string{"Payment Required"}},
	{403, []string{"Forbidden"}},
	{404, []string{"Not Found"}},
	{405, []string{"Method Not Allowed"}},
	{406, []string{"Not Acceptable"}},
	{407, []string{"Proxy Authentication Required"}},
	{408, []string{"Request Timeout"}},
	{409, []string{"Conflict"}},
	{410, []string{"Gone"}},
	{411, []string{"Length Required"}},
	{412, []string{"Precondition Failed"}},
	{413, []string{"Request Entity Too Large"}},
	{414, []string{"Request-URI Too Large"}},
	{415, []string{"Unsupported Media Type"}},
	{416, []string{"Request Range Not Satisfiable"}},
	{417, []string{"Expectation Failed"}},
	{418, []string{"I'm a teapot"}},                     // RFC 2324
	{419, []string{"Page Expired (Laravel Framework)"}}, // unofficial
	{420, []string{
		"Enhance Your Calm (Twitter)",       // unofficial
		"Method Failure (Spring Framework)", // unofficial
	}},
	{421, []string{"Misdirected Request"}},  // RFC 7540
	{422, []string{"Unprocessable Entity"}}, // RFC 2518 (WebDAV)
	{423, []string{"Locked"}},               // RFC 2518 (WebDAV)
	{424, []string{"Failed Dependency"}},    // RFC 2518 (WebDAV)
	{425, []string{"No code"}},              // WebDAV Advanced Collections
	{426, []string{"Upgrade Required"}},     // RFC 2817
	{428, []string{"Precondition Required"}},
	{429, []string{"Too Many Requests"}},
	{430, []string{"Request Header Fields Too Large (Shopify)"}}, // unofficial
	{431, []string{"Request Header Fields Too Large"}},
	{440, []string{"Login Time-out (IIS)"}},                             // unofficial
	{444, []string{"No Response (nginx)"}},                              // unofficial
	{449, []string{"Retry with (IIS)"}},                                 // unofficial
	{450, []string{"Blocked by Windows Parental Controls (Microsoft)"}}, // unofficial
	{451, []string{
		"Unavailable For Legal Reasons", // RFC 7725
		"Redirect (IIS)",                // unofficial
	}},
	{460, []string{"Client Closed Connection Before Idle Timeout (AWS Elastic Load Balancer)"}}, // unofficial
	{463, []string{"Too Many IP Addresses in X-Forwarded-For (AWS Elastic Load Balancer)"}},     // unofficial
	{494, []string{"Request header too large (nginx)"}},                                         // unofficial
	{495, []string{"SSL Certificate Error (nginx)"}},                                            // unofficial
	{496, []string{"SSL Certificate Required (nginx)"}},                                         // unofficial
	{497, []string{"HTTP Request Sent to HTTPS Port (nginx)"}},                                  // unofficial
	{498, []string{"Invalid Token (ArcGIS)"}},                                                   // unofficial
	{499, []string{
		"Token Required (ArcGIS)",       // unofficial
		"Client Closed Request (nginx)", // unofficial
	}},
	{500, []string{"Internal Server Error"}},
	{501, []string{"Not Implemented"}},
	{502, []string{"Bad Gateway"}},
	{503, []string{"Service Unavailable"}},
	{504, []string{"Gateway Timeout"}},
	{505, []string{"HTTP Version Not Supported"}},
	{506, []string{"Variant Also Negotiates"}},                             // RFC 2295
	{507, []string{"Insufficient Storage"}},                                // RFC 2518 (WebDAV)
	{508, []string{"Loop Detected"}},                                       // RFC 5842 (WebDAV)
	{509, []string{"Bandwidth Limit Exceeded (Apache Web Server/cPanel)"}}, // unofficial
	{510, []string{"Not Extended"}},                                        // RFC 2774
	{511, []string{"Network Authentication Required"}},                     // RFC 6585
	{520, []string{"Unknown Error (Cloudflare)"}},                          // unofficial
	{521, []string{"Web Server Is Down (Cloudflare)"}},                     // unofficial
	{522, []string{"Connection Timed Out (Cloudflare)"}},                   // unofficial
	{523, []string{"Origin Is Unreachable (Cloudflare)"}},                  // unofficial
	{524, []string{"A Timeout Occurred (Cloudflare)"}},                     // unofficial
	{525, []string{"SSL Handshake Failed (Cloudflare)"}},                   // unofficial
	{526, []string{"Invalid SSL Certificate (Cloudflare)"}},                // unofficial
	{527, []string{"Railgun Error (Cloudflare)"}},                          // unofficial
	{530, []string{
		"Site is frozen (Pantheon)",     // unofficial
		"Origin DNS Error (Cloudflare)", // unofficial
	}},
	{598, []string{"Network read timeout error (unofficial)"}}, // unofficial
}
