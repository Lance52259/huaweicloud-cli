# UpdateUser

This API is used to modify user parameters.

- Service: RocketMQ (RocketMQ)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/instances/{{instance_id}}/users/{{user_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for querying all instances to obtain the instance ID. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --user_name
    required    string    path    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --access_key
    required    string    body    **Definition**
    Username.
    **Constraints**
    Starts with a letter, consists of 7 to 64 characters, and contains only letters, digits, hyphens (-), and underscores (_).
    **Range**
    N/A
    **Default value**
    N/A
  --secret_key
    required    string    body    **Definition**
    Key. If the key is empty, the key is not updated and the old key is still used.
    **Constraints**
    8 to 32 characters.
    Contain at least three of the following character types:
    - Uppercase letters
    - Lowercase letters
    - Digits
    - Special characters`~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/?
    Cannot be the username or the username spelled backwards.
    **Range**
    N/A
    **Default Value**
    N/A
  --admin
    optional    boolean    body    **Definition**
    Whether the user is an administrator.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  --default_group_perm
    optional    string    body    **Definition**
    Default consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  --default_topic_perm
    optional    string    body    **Definition**
    Default topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permissions.
    - **SUB**: subscribe permissions.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  --group_perms.[N].name
    optional    string    body    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --group_perms.[N].perm
    optional    string    body    **Definition**
    Consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permissions.
    - **DENY**: no permission.
    
    **Default Value**
    N/A
  --topic_perms.[N].name
    optional    string    body    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
  --topic_perms.[N].perm
    optional    string    body    **Definition**
    Topic permission.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permissions.
    - **SUB**: subscribe permissions.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  --white_remote_address
    optional    string    body    **Definition**
    IP address whitelist.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RocketMQ UpdateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RocketMQ UpdateUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_key": "value",
    "admin": true,
    "default_group_perm": "value",
    "default_topic_perm": "value",
    "group_perms": [
      {
        "name": "value",
        "perm": "value"
      }
    ],
    "secret_key": "value",
    "topic_perms": [
      {
        "name": "value",
        "perm": "value"
      }
    ],
    "white_remote_address": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "user_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RocketMQ UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_key
    string    **Definition**
    Username.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  secret_key
    string    **Definition**
    Key.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  white_remote_address
    string    **Definition**
    IP address whitelist.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  admin
    boolean    **Definition**
    Whether the user is an administrator.
    **Constraints**
    N/A
    **Range**
    - **true**: Yes
    - **false**: No
    **Default Value**
    N/A
  default_topic_perm
    string    **Definition**
    Default topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  default_group_perm
    string    **Definition**
    Default consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permission.
    - **DENY**: no permission.
    **Default Value**
    N/A
  topic_perms.[N].name
    string    **Definition**
    Topic name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  topic_perms.[N].perm
    string    **Definition**
    Topic permissions.
    **Constraints**
    N/A
    **Range**
    - **PUB**: publish permission.
    - **SUB**: subscribe permission.
    - **PUB|SUB**: subscribe and publish permissions.
    - **DENY**: no permission.
    **Default Value**
    N/A
  group_perms.[N].name
    string    **Definition**
    Consumer group name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  group_perms.[N].perm
    string    **Definition**
    Consumer group permissions.
    **Constraints**
    N/A
    **Range**
    - **SUB**: subscribe permission.
    - **DENY**: no permission.
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key": "test_01",
  "admin": false,
  "default_group_perm": "DENY",
  "default_topic_perm": "SUB",
  "group_perms": [],
  "secret_key": "Abcd1234!",
  "topic_perms": [],
  "white_remote_address": ""
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
