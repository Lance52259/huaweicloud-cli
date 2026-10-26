# ListResponseCodeTimeline

This API is used to query response code statistics.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/overviews/response-code/timeline`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --from
    required    integer    query    **Definition**
    Start time (timestamp in milliseconds). This parameter must be used together with **to**.
    **Constraints**
    from <= to
    **Range**
    The maximum range from **from** to **to** is 30 days.
    **Default Value**
    N/A
  --to
    required    integer    query    **Definition**
    End time (timestamp in milliseconds). This parameter must be used together with **from**.
    **Constraints**
    The maximum range from **from** to **to** is 30 days.
    **Range**
    The end time cannot be later than the end time of the current day.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --group_by
    optional    string    query    **Definition**
    Display dimension. For example, the value is **DAY** if data is displayed by the day.
    **Constraints**
    N/A
    **Range**
    - DAY
    **Default Value**
    N/A
  --hosts
    optional    array<string>    query    **Definition**
    ID list of domain names to be queried, which can be obtained by calling the API for querying domain names protected by dedicated WAF engines (ListPremiumHost) or the API for querying domain names protected by cloud WAF (ListHost). If no parameter is specified, data of all domain names is queried.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --instances
    optional    array<string>    query    **Definition**
    List of instance IDs for the query. You can obtain it by calling the **ListInstance** API for querying the list of dedicated WAF instances.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --response_source
    optional    string    query    **Definition**
    Response source.
    **Constraints**
    N/A
    **Range**
    - WAF
    - UPSTREAM
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListResponseCodeTimeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListResponseCodeTimeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "from": 1,
    "group_by": "value",
    "hosts": [
      "value1"
    ],
    "instances": [
      "value1"
    ],
    "response_source": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListResponseCodeTimeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  [N].key
    string    **Definition**
    Key value identifier, which is used to identify protection statistics types.
    **Constraints**
    N/A
    **Range**
     - **ACCESS**: total number of requests
     - **CRAWLER**: bot mitigation
     - **ATTACK**: total number of attacks
     - **WEB_ATTACK**: basic web protection
     - **PRECISE**: precise protection
     - **CC**: CC attack protection
    **Default Value**
    N/A
  [N].timeline.[N].time
    integer    Time point.
  [N].timeline.[N].num
    integer    Quantity.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "key": "ACCESS",
    "timeline": [
      {
        "num": 15820,
        "time": 1714521600000
      },
      {
        "num": 16358,
        "time": 1714525200000
      },
      {
        "num": 14982,
        "time": 1714528800000
      },
      {
        "num": 13650,
        "time": 1714532400000
      }
    ]
  }
]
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
