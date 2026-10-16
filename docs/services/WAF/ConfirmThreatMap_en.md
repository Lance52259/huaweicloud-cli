# ConfirmThreatMap

This API is used to query the event types supported by alarm notifications.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/tag/threat/map`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WAF ConfirmThreatMap --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  threats.[N]
    array<string>    **Definition**
    Event types available in alarm notifications.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.cmdi
    string    **Definition**
    Command injection attack, where an attacker injects malicious commands to perform unauthorized operations.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.llm_prompt_injection
    string    **Definition**
    LLM prompt injection attack, where an attacker constructs special inputs to tamper with the prompts of an AI model.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.anticrawler
    string    **Definition**
    Website anti-crawler policy, which is used to prevent automated programs from illegally obtaining website content.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.custom_custom
    string    **Definition**
    Precise protection, which is a custom security protection policy based on specific rules.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.third_bot_river
    string    **Definition**
    Third-party bot, which is an automated interaction program from a third-party service.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.robot
    string    **Definition**
    Malicious crawler, which is an automated program used to illegally obtain data or launch attacks.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.custom_idc_ip
    string    **Definition**
    IDC intelligence, which is threat intelligence based on data center IP addresses.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.antiscan_dir_traversal
    string    **Definition**
    Directory traversal protection, which prevents attackers from accessing system files through directory traversal.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.advanced_bot
    string    **Definition**
    Advanced bot, which is an automated program with complex behavior patterns.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.xss
    string    **Definition**
    XSS attack, where an attacker obtains user information by injecting malicious scripts.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.antiscan_high_freq_scan
    string    **Definition**
    Scanning blocking, which identifies and blocks abnormal high-frequency requests.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.webshell
    string    **Definition**
    Web shells, which are malicious programs uploaded by attackers to remotely control websites.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.cc
    string    **Definition**
    CC attack, a challenge attack, exhausting server resources by sending a large number of requests
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.botm
    string    **Definition**
    BOT attacks: malicious attacks using automated programs
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.illegal
    string    **Definition**
    Invalid request, which violates security policies or service rules.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.llm_prompt_sensitive
    string    **Definition**
    Large model prompt word compliance detection, identifying sensitive information in prompts
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.sqli
    string    **Definition**
    SQL injection: Attackers inject malicious SQL statements to obtain or tamper with data.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.lfi
    string    **Definition**
    Local file inclusion: Attackers exploit this vulnerability to include local files to obtain information.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.antitamper
    string    **Definition**
    Web Tamper Protection, Protecting Website Content from Unauthorized Modification
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.custom_geoip
    string    **Definition**
    geolocation access control: geographical location-based access control policy
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.rfi
    string    **Definition**
    Remote file inclusion: Attackers exploit this vulnerability to execute malicious code using remote files.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.vuln
    string    **Definition**
    Other types of attacks, unclassified security vulnerabilities or attacks
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.llm_response_sensitive
    string    **Definition**
    The foundation model responds to compliance detection and identifies sensitive information in the AI model output.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.custom_whiteblackip
    string    **Definition**
    IP address blacklist and whitelist, IP address-based access control policy
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  locale.leakage
    string    **Definition**
    Website information leakage and accidental exposure of sensitive information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "locale": {
    "advanced_bot": "Advanced bot",
    "anticrawler": "Anti-crawler protection",
    "antiscan_dir_traversal": "Directory traversal protection",
    "antiscan_high_freq_scan": "Scanning blocking",
    "antitamper": "Web tamper protection",
    "botm": "Bot attacks",
    "cc": "CC attacks",
    "cmdi": "Command injection",
    "custom_custom": "Precise protection",
    "custom_geoip": "Geolocation access control",
    "custom_idc_ip": "IDC intelligence",
    "custom_whiteblackip": "IP address blacklists or whitelists",
    "illegal": "Invalid request.",
    "leakage": "Information leakage",
    "lfi": "Local file inclusion",
    "llm_prompt_injection": "LLM prompt injection",
    "llm_prompt_sensitive": "LLM prompt compliance check",
    "llm_response_sensitive": "LLM response compliance check",
    "rfi": "Remote file inclusion",
    "robot": "Malicious crawlers",
    "sqli": "SQL injection",
    "third_bot_river": "Third-party bot",
    "vuln": "Other types of attacks",
    "webshell": "Website Trojans",
    "xss": "XSS attacks"
  },
  "threats": [
    "xss",
    "sqli",
    "cmdi",
    "robot",
    "lfi",
    "rfi",
    "webshell",
    "cc",
    "custom_custom",
    "custom_whiteblackip",
    "custom_geoip",
    "custom_idc_ip",
    "antitamper",
    "anticrawler",
    "third_bot_river",
    "antiscan_high_freq_scan",
    "antiscan_dir_traversal",
    "leakage",
    "illegal",
    "vuln",
    "advanced_bot",
    "botm",
    "llm_prompt_injection",
    "llm_prompt_sensitive",
    "llm_response_sensitive"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
