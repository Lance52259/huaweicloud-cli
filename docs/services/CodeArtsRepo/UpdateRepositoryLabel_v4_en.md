# UpdateRepositoryLabel

This API is used to modify a repository tag.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/repositories/{{repository_id}}/label`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --repository_id
    required    integer    path    **Definition**
    You can call the API used to [[query all repositories of the user](https://support.huaweicloud.com/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk)[[query all repositories of the user](https://support.huaweicloud.com/intl/en-us/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_hk_ch)[[query all repositories of the user](https://support.huaweicloud.com/eu/api-codeartsrepo/ListUserAllRepositories.html)](tag:hws_eu)[query project list](tag:hcs,hcs_sm) to query the project list to obtain the repository ID.
    **Constraints**
    N/A
    **Default Value**
    N/A
  --name
    required    string    body    **Definition:**
    Tag name.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --color
    optional    string    body    **Definition:**
    Tag color, which is provided in a 6-character hexadecimal format starting with sign (#) (for example, #FFAABB).
    **Constraints:**
    N/A.
    **Value range:**
    Regular expression: `^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
    **Default value:**
    N/A.
  --description
    optional    string    body    **Definition:**
    Description.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --expires_at
    optional    string    body    **Definition:**
    Expiration time.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --new_name
    optional    string    body    **Definition:**
    New tag name.
    **Constraints:**
    N/A.
    **Value range:**
    N/A.
    **Default value:**
    N/A.
  --priority
    optional    integer    body    **Definition:**
    Priority.
    **Constraints:**
    N/A.
    **Value range:**
    0–30
    **Default value:**
    N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "color": "string",
    "description": "string",
    "expires_at": "string",
    "name": "string",
    "new_name": "string",
    "priority": 0
  },
  "path": {
    "repository_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsRepo UpdateRepositoryLabel/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    integer    **Definition:**
    Tag ID.
    **Value range:**
    1–2147483647
  name
    string    **Definition:**
    Tag name.
    **Value range:**
    N/A.
  color
    string    **Definition:**
    Tag color, which is provided in a 6-character hexadecimal format starting with sign (#) (for example, #FFAABB).
    **Value range:**
    Regular expression: `^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
  description
    string    **Definition:**
    Description.
    **Value range:**
    N/A.
  text_color
    string    **Definition:**
    Font color, which is provided in a 6-digit hexadecimal format starting with sign (#) (for example, #FFAABB).
    **Value range:**
    Regular expression: `^#([a-fA-F0-9]{6}|[a-fA-F0-9]{3})$`
  expires_at
    string    **Definition:**
    Expiration time.
    **Value range:**
    N/A.
  is_expired
    boolean    **Definition:**
    Whether it is invalid.
    **Value range:**
    N/A.
  open_merge_requests_count
    integer    **Definition:**
    Number of enabled MRs to be associated.
    **Constraints:**
    This field is returned by the MR repository.
    **Value range:**
    0–2147483647
  open_change_request_count
    integer    **Definition:**
    Number of enabled CRs to be associated.
    **Constraints:**
    This field is returned by the CR repository.
    **Value range:**
    0–2147483647
  priority
    integer    **Definition:**
    Priority.
    **Value range:**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "color": "#000",
  "description": "4562",
  "expires_at": null,
  "id": 24,
  "is_expired": false,
  "name": "bug22231",
  "open_merge_requests_count": 0,
  "priority": 0,
  "text_color": "#FFFFFF"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
