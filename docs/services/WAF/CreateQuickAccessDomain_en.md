# CreateQuickAccessDomain

This API is used to modify the DNS records of the domain name to quickly connect it to WAF.

- Service: WAF (WAF)
- API Version: v1
- Request: `POST /v1/{{projectid}}/waf/dns-domain/{{instanceid}}/access`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --instanceid
    required    string    path    **Definition**
    Domain name ID.
    **Constraints**
    N/A
    **Range**
    The value contains 32 characters. Only letters and digits are supported.
    **Default Value**
    N/A
  --projectid
    required    string    path    **Definition**
    Project ID. To obtain it, log in to the Huawei Cloud console, click the username, choose **My Credentials**, and find the project ID in the **Projects** list.
    **Constraints**
    N/A
    **Range**
    The value contains 32 characters. Only letters and digits are supported.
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
```

## Examples

```bash
hcloud WAF CreateQuickAccessDomain --cli-profile=profileName --instanceid=value --projectid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Status of the asynchronous task, for example, **RUNNING**, **SUCCESS**, or **FAILED**.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  message
    string    **Definition**
    Description of the asynchronous task, which indicates the progress or result of the current task.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  job_id
    string    **Definition**
    ID of an asynchronous task, which uniquely identifies the task progress or result.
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
  "job_id": "ee335384e4b24c1daf698756c274132e",
  "message": "Transfer protection event data.",
  "status": "RUNNING"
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
