# ListDesktopsConnectStatus

Queries desktop connection statuses.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/connect-desktops`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connect_status
    optional    string    query    Desktop connection status.
    
    - **UNREGISTER**: unregistered (a desktop is automatically registered after being started). After a desktop is shut down, it is in the unregistered status.
    - **REGISTERED**: The desktop has been registered and can be logged in to.
    - **CONNECTED**: The desktop has been logged in to and is being used.
    - **DISCONNECTED**: The desktop is disconnected from the client because the client window is closed or the networking between the client and desktop is interrupted.
  --limit
    optional    integer    query    Number of data records to be returned in the query result. This parameter is used for pagination query. The value ranges from 0 to 2,000. The default value is **100**.
  --offset
    optional    integer    query    Sequence number of the first data record to be returned. This parameter is used for pagination query. The value ranges from 0 (default) to 2,000.
  --user_names
    optional    array<string>    query    Desktop user. Up to 100 users can be filtered in batches.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListDesktopsConnectStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListDesktopsConnectStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "connect_status": "value",
    "limit": 1,
    "offset": 1,
    "user_names": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListDesktopsConnectStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  desktops.[N].desktop_id
    string    Desktop ID.
  desktops.[N].desktop_name
    string    Desktop name.
  desktops.[N].connect_status
    string    Desktop connection status.
    
    - **UNREGISTER**: unregistered (a desktop is automatically registered after being started). After a desktop is shut down, it is in the unregistered status.
    - **REGISTERED**: The desktop has been registered and can be logged in to.
    - **CONNECTED**: The desktop has been logged in to and is being used.
    - **DISCONNECTED**: The desktop is disconnected from the client because the client window is closed or the networking between the client and desktop is interrupted.
  desktops.[N].attach_users.[N].id
    string    If **type** is set to **USER**, enter the user ID. If **type** is set to **GROUP**, enter the user group ID. The backend service checks whether the group ID exists.
  desktops.[N].attach_users.[N].name
    string    Name of the object assigned with a desktop. If **type** is set to **USER**, enter the username. If **type** is set to **GROUP**, enter the user group name.
    - If **type** is set to **USER**, the value is the username of the desktop user. After the desktop is assigned, the user can log in to the desktop. Only letters, digits, hyphens (-), and underscores (_) are allowed. When the domain type is **LITE_AD**, the value contains 1 to 20 characters starting with a letter. When the domain type is **LOCAL_AD**, the value contains 1 to 64 characters starting with a letter or digit. A Windows desktop username can contain a maximum of 20 characters, and a Linux desktop username can contain a maximum of 64 characters. The backend service checks whether the username exists. The username cannot be the same as the desktop name.
    - If **type** is set to **GROUP**, the value can contain only letters, digits, hyphens (-), and underscores (_).
  desktops.[N].attach_users.[N].user_group
    string    User group to which the desktop user belongs.
    - **sudo**: Linux administrator group
    - **default**: default Linux user group
    - **administrators**: Windows administrator group. Administrators have full access to the desktop and can make any required changes except for forbidden operations.
    - **users**: standard Windows user group. Standard users can use most software programs and change system settings that do not affect other users.
  desktops.[N].attach_users.[N].type
    string    Object type. Options:
    - **USER**: user
    - **GROUP**: user group
  total_count
    integer    Total number of desktops.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "desktops": [
    {
      "attach_users": [
        {
          "id": "string",
          "name": "string",
          "type": "USER",
          "user_group": "string"
        }
      ],
      "connect_status": "string",
      "desktop_id": "string",
      "desktop_name": "string"
    }
  ],
  "total_count": 0
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
