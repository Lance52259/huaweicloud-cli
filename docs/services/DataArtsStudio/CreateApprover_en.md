# CreateApprover

Create an approver.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v2/{{project_id}}/design/approvals/users`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --approver_name
    required    string    body    Approver name.
  --user_id
    required    string    body    Approver ID.
  --app_name
    optional    string    body    Name of the application that invokes the review system, which is customized by R&D engineers.
  --email
    optional    string    body    Indicates the email address.
  --email_notify
    optional    boolean    body    Email Notification.
  --phone_number
    optional    string    body    Phone number.
  --sms_notify
    optional    boolean    body    SMS notification.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio CreateApprover --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio CreateApprover --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "app_name": "string",
    "approver_name": "string",
    "email": "string",
    "email_notify": true,
    "phone_number": "string",
    "sms_notify": true,
    "user_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio CreateApprover --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value.id
    string    Application ID, which is a string
  data.value.approver_name
    string    Approver name.
  data.value.user_id
    string    Approver ID.
  data.value.user_name
    string    Approver name.
  data.value.email
    string    Email information.
  data.value.user_type
    string    User type.
    Options:
    - BIZ_METRIC_OWNER: business metric owner
    - APPROVER: approver
    - The owner of BIZ_METRIC_OWNER_AND_APPROVER: business metrics is the reviewer.
  data.value.phone_number
    string    Phone number.
  data.value.create_by
    string    Creator.
  data.value.create_time
    string    Creation time. The format complies with RFC3339 and is accurate to seconds. The UTC time zone is yyyy-mm-ddTHH:MM:SSZ, for example, 1970-01-01T00:00:00Z.
  data.value.app_name
    string    Name of the service system
  data.value.topic_urn
    string    SMN topic URN.
  data.value.project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "app_name": "string",
      "approver_name": "string",
      "create_by": "string",
      "create_time": "string",
      "email": "string",
      "id": "string",
      "phone_number": "string",
      "project_id": "string",
      "topic_urn": "string",
      "user_id": "string",
      "user_name": "string",
      "user_type": "BIZ_METRIC_OWNER"
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
