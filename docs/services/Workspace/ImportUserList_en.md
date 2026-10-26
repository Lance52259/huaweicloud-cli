# ImportUserList

Imports the user list.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/users/desktop-users/action/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --subnet_id
    optional    string    query    Subnet ID.
  --vpc_id
    optional    string    query    VPC ID.
  --file
    optional    file    formData    The imported user file.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ImportUserList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ImportUserList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ImportUserList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error code.
  error_msg
    string    Error message.
  error_detail
    string    Error details.
  encoded_authorization_message
    string    Encrypted detailed reason for rejection. You can call the API **decode-authorization-message** of STS to decrypt the reason.
  user_detail_list.[N].id
    string    User ID.
  user_detail_list.[N].user_name
    string    Username.
  user_detail_list.[N].domain
    string    Domain to which the user belongs. If this parameter is empty, the primary domain is used by default.
  user_detail_list.[N].user_email
    string    Email address.
  user_detail_list.[N].permission_group
    string    Permission group.
  user_detail_list.[N].desktop_name
    string    Desktop name.
  user_detail_list.[N].desktop_ip
    string    Desktop IP address.
  user_detail_list.[N].description
    string    Description.
  failed_detail_list.[N].id
    string    User ID.
  failed_detail_list.[N].user_name
    string    Username.
  failed_detail_list.[N].domain
    string    Domain to which the user belongs. If this parameter is empty, the primary domain is used by default.
  failed_detail_list.[N].user_email
    string    Email address.
  failed_detail_list.[N].permission_group
    string    Permission group.
  failed_detail_list.[N].desktop_name
    string    Desktop name.
  failed_detail_list.[N].desktop_ip
    string    Desktop IP address.
  failed_detail_list.[N].description
    string    Description.
  total_count
    integer    Number of users in the list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "failed_detail_list": [
    {
      "desktop_name": "lzz3",
      "id": "4",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    }
  ],
  "total_count": 3,
  "user_detail_list": [
    {
      "desktop_name": "lzz",
      "id": "2",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    },
    {
      "desktop_name": "lzz2",
      "id": "3",
      "permission_group": "default",
      "user_email": "lzz@huawei.com",
      "user_name": "lzz"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
