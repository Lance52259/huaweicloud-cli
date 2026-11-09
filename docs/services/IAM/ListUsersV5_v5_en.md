# ListUsersV5

This API is used to list IAM users.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_key_id
    optional    string    query    Permanent access key ID (AK).
  --group_id
    optional    string    query    Group ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
  --service_specific_credential_id
    optional    string    query    **Definition**
    ID of a service-specific credential.
    
    **Constraints**
    N/A
    
    **Range**
    The value is fixed at 20 characters in the format of **HSSC** followed by 16 random characters. Only letters and digits are allowed.
    
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM ListUsersV5/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM ListUsersV5/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "access_key_id": "value",
    "group_id": "value",
    "limit": 1,
    "marker": "value",
    "service_specific_credential_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM ListUsersV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].description
    string    IAM user description. The value can contain 0 to 255 characters and cannot contain the following special characters: @, #, %, &, <, >, \\, $, ^, and *.
  users.[N].user_name
    string    IAM username. The value contains 1 to 64 characters, including only letters, digits, underscores (_), hyphens (-), periods (.), and spaces, and cannot start with a digit.
  users.[N].is_root_user
    boolean    Indicates whether an IAM user is a root user.
  users.[N].created_at
    string    Time when an IAM user was created.
  users.[N].user_id
    string    IAM user ID.
  users.[N].urn
    string    Uniform resource name.
  users.[N].enabled
    boolean    Indicates whether an IAM user is enabled.
  page_info.next_marker
    string    If this parameter exists, there are subsequent items that are not displayed in the current response body. The value can be used as the pagination marker parameter for the next request to obtain information about the next page. This API can be repeatedly called until this field does not exist.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
  },
  "users": [
    {
      "created_at": "2023-04-26T03:49:42Z",
      "description": "description",
      "enabled": true,
      "is_root_user": false,
      "urn": "iam::accountid:user:name",
      "user_id": "string",
      "user_name": "name"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
