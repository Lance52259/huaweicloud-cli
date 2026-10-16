# ShowEvent

This API is used to query details about an event of a specified ID.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/event/{{eventid}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**
    Language of the geographical location to which the client IP address belongs. The default value is **en-us**.
    **Constraints**
    N/A
    **Range**
    - **zh-cn**: Chinese
    - **en-us**: English
    **Default Value**
    en-us
  --eventid
    required    string    path    **Definition**
    Event ID. You can call the **ListEvent** API to obtain the event ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
```

## Examples

```bash
hcloud WAF ShowEvent --cli-profile=profileName --project_id=value --eventid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of attack events.
  items.[N].time
    integer    Timestamp when the attack occurred (unit: ms).
  items.[N].policyid
    string    Policy ID.
  items.[N].sip
    string    Source IP address, which is the IP address of the web visitor, or potential attacker.
  items.[N].host
    string    Domain name.
  items.[N].url
    string    Attacked URL.
  items.[N].attack
    string    Attack type.
  items.[N].rule
    string    ID of the hit rule.
  items.[N].action
    string    Protective action.
  items.[N].cookie
    string    Cookie of the attack request.
  items.[N].headers
    object    Header of the attack request.
  items.[N].host_id
    string    ID of the attacked domain name.
  items.[N].id
    string    Event ID.
  items.[N].payload
    string    Malicious payload.
  items.[N].payload_location
    string    Malicious payload location.
  items.[N].region
    string    Geographical location of the source IP address.
  items.[N].process_time
    integer    Processing duration.
  items.[N].request_line
    string    Request line of the attack request.
  items.[N].response_size
    integer    Response body size (byte).
  items.[N].response_time
    integer    Response time (ms).
  items.[N].status
    string    Response code.
  items.[N].request_body
    string    Request body.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "action": "block",
      "attack": "vuln",
      "cookie": "HWWAFSESID=2a0bf76a111c93926d; HWWAFSESTIME=1650505086260",
      "headers": {
        "accept-encoding": "gzip",
        "host": "x.x.x.x:81",
        "lb-id": "68d3c435-2607-45e0-a5e2-38980544dd45",
        "ls-id": "c0d957e6-26a8-4f2e-8216-7fc9332a250f",
        "user-agent": "Mozilla/5.0 (Windows NT 10.0; rv:78.0) Gecko/20100101 CSIRTx/2022"
      },
      "host": "x.x.x.x:xxxxxx-xxx-xxx-xxx-xxxxxxxxx",
      "host_id": "e093a352fd3a4ddd994c585e2e1dda59",
      "id": "09-0000-0000-0000-12120220421093806-a60a6166",
      "payload": " /mobile/dbconfigreader.jsp",
      "payload_location": "uri",
      "policyid": "173ed802272a4b0798049d7edffeff03",
      "process_time": 0,
      "region": "Reserved IP",
      "request_body": "{}",
      "request_line": "GET /mobile/DBconfigReader.jsp",
      "response_size": 3318,
      "response_time": 0,
      "rule": "091004",
      "sip": "x.x.x.x",
      "status": "418",
      "time": 1650505086000,
      "url": "/mobile/DBconfigReader.jsp"
    }
  ],
  "total": 1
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
