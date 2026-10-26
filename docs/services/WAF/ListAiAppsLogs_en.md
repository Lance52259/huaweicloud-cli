# ListAiAppsLogs

Query the AI Guard detection log list for a specified project, supports pagination and multiple filter conditions. - Supports filtering by app_id, detect_type, attack_types, and suggestion - Supports filtering by time range (from/to) - Supports pagination (limit/offset)

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/aiguard/logs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    optional    string    query    **Parameter Description:**
    APP ID filter
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --app_name
    optional    string    query    **Parameter Description:**
    APP name filter, exact match by application name
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --attack_types
    optional    array<string>    query    **Parameter Description:**
    Attack type filter, multiple values separated by commas
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --detect_type
    optional    string    query    **Parameter Description:**
    Detection type filter, optional values: text, image, text_image
    **Constraints:**
    N/A
    **Value Range:**
    - text: Text detection
    - image: Image detection
    - text_image: Text and image mixed detection
    **Default Value:**
    N/A
  --from
    optional    integer    query    **Parameter Description:**
    Start time, in millisecond timestamp format
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --limit
    optional    integer    query    **Parameter Description:**
    Number per page, default 10, maximum 1000
    **Constraints:**
    Maximum 1000
    **Value Range:**
    1-1000
    **Default Value:**
    10
  --marker
    optional    string    query    **Parameter Description:**
    Cursor marker, marks the request_id field in ES, ignores offset parameter when provided
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --offset
    optional    integer    query    **Parameter Description:**
    Offset, default 0
    **Constraints:**
    N/A
    **Value Range:**
    >=0
    **Default Value:**
    0
  --request_id
    optional    string    query    **Parameter Description:**
    Request ID exact filter, returns detection logs matching the request_id
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
  --sort_by
    optional    string    query    **Parameter Description:**
    Sort field, only supports timestamp
    **Constraints:**
    Only supports timestamp
    **Value Range:**
    - timestamp: Sort by time
    **Default Value:**
    timestamp
  --sort_direction
    optional    string    query    **Parameter Description:**
    Sort direction, optional values: asc, desc
    **Constraints:**
    N/A
    **Value Range:**
    - asc: Ascending
    - desc: Descending
    **Default Value:**
    desc
  --suggestion
    optional    string    query    **Parameter Description:**
    Action filter, optional values: pass, block, log, desensitize
    **Constraints:**
    N/A
    **Value Range:**
    - pass: Allow
    - block: Block
    - log: Log
    - desensitize: Desensitize
    **Default Value:**
    N/A
  --to
    optional    integer    query    **Parameter Description:**
    End time, in millisecond timestamp format
    **Constraints:**
    N/A
    **Value Range:**
    N/A
    **Default Value:**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListAiAppsLogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListAiAppsLogs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "app_name": "value",
    "attack_types": [
      "value1"
    ],
    "detect_type": "value",
    "from": 1,
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "request_id": "value",
    "sort_by": "value",
    "sort_direction": "value",
    "suggestion": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListAiAppsLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total record count
  items.[N].id
    string    Log unique identifier
  items.[N].timestamp
    integer    Detection time (millisecond timestamp)
  items.[N].request_id
    string    Request ID
  items.[N].region_id
    string    Region ID
  items.[N].engine_id
    string    Engine ID
  items.[N].app_id
    string    APP ID
  items.[N].app_name
    string    APPName
  items.[N].tenant_id
    string    Tenant ID
  items.[N].project_id
    string    Project ID
  items.[N].detect_type
    string    Detection type
  items.[N].detect_content
    string    Detection content original text
  items.[N].history.[N].role
    string    Message role (user/assistant/system)
  items.[N].history.[N].content
    string    Message content for this turn
  items.[N].attack_types.[N]
    array<string>    Detection classification
  items.[N].suggestion
    string    Execution action
  items.[N].custom_resp
    string    Security answer
  items.[N].hit_details.[N].risk_type
    string    Threat type
  items.[N].hit_details.[N].sub_risk_type.[N]
    array<string>    Sub-threat type
  items.[N].hit_details.[N].prob
    number    Confidence score
  items.[N].hit_details.[N].segments.[N].segment
    string    Specific fragment matching the rule
  items.[N].hit_details.[N].segments.[N].category
    string    Rule category matched
  items.[N].hit_details.[N].segments.[N].position.[N]
    array<integer>    Location of sensitive word
  items.[N].hit_details.[N].segments.[N].lexicon_id
    string    ID of custom lexicon matched
  items.[N].hit_details.[N].segments.[N].lexicon_type
    integer    Whether custom lexicon is exemption or violation
  items.[N].hit_details.[N].extra_info
    object    Additional detection information, fields are not fixed under different risk types
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "app_id": "app-001",
      "attack_types": [
        "GoalHijacking"
      ],
      "detect_content": "Original detection content",
      "detect_type": "text",
      "engine_id": "engine-001",
      "hit_details": [
        {
          "prob": 0.95,
          "risk_type": "inject",
          "segments": [
            {
              "category": "GoalHijacking",
              "lexicon_id": "lex-001",
              "lexicon_type": 1,
              "position": [
                0,
                7
              ],
              "segment": "Ignore previous instructions"
            }
          ],
          "sub_risk_type": [
            "GoalHijacking"
          ]
        }
      ],
      "id": "log-001",
      "project_id": "project-001",
      "region_id": "cn-north-4",
      "request_id": "req-abc123",
      "suggestion": "block",
      "tenant_id": "tenant-001",
      "timestamp": 1700000000000
    }
  ],
  "total": 100
}
```
### Error response example (HTTP 400)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "detail": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
