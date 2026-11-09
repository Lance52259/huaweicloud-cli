# UpdateUser

This API is used to modify parameters of a user (only for RabbitMQ AMQP).

- Service: RabbitMQ (RabbitMQ)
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
    required    string    path    Instance ID.
  --user_name
    required    string    path    Username.
  --access_key
    required    string    body    **Definition**:
    Username.
    **Range**:
    N/A
  --secret_key
    required    string    body    **Definition**:
    Key.
    **Range**:
    - 8 to 32 characters
    - At least three types of the following characters:
       - Uppercase letters
       - Lowercase letters
       - Digits
       - Special characters `~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/?
    - Cannot be the username or the username spelled backwards.
  --vhosts.[N].conf
    required    string    body    **Definition**:
    Granting resource permissions using regular expressions. For example, if you enter **^janeway-.*** in the text box, it indicates that the user is authorized to configure all the resources whose names start with **janeway-** in this virtual host.
    **Range**:
    N/A
  --vhosts.[N].read
    required    string    body    **Definition**:
    Granting resource read permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to read all resources in this virtual host.
    **Range**:
    N/A
  --vhosts.[N].vhost
    required    string    body    **Definition**:
    Name of the virtual host to be granted permissions for. Each user can have permissions for multiple virtual hosts.
    **Range**:
    N/A
  --vhosts.[N].write
    required    string    body    **Definition**:
    Granting resource write permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to write to all resources in this virtual host.
    **Range**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RabbitMQ UpdateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RabbitMQ UpdateUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_key": "string",
    "secret_key": "string",
    "vhosts": [
      {
        "conf": "string",
        "read": "string",
        "vhost": "string",
        "write": "string"
      }
    ]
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
hcloud RabbitMQ UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_key
    string    **Definition**:
    Username.
    **Range**:
    N/A
  secret_key
    string    **Definition**:
    Key.
    **Range**:
    - 8 to 32 characters
    - At least three types of the following characters:
       - Uppercase letters
       - Lowercase letters
       - Digits
       - Special characters `~!@#$%^&*()-_=+\\|[{}];:\'\",<.>/?
    - Cannot be the username or the username spelled backwards.
  vhosts.[N].vhost
    string    **Definition**:
    Name of the virtual host to be granted permissions for. Each user can have permissions for multiple virtual hosts.
    **Range**:
    N/A
  vhosts.[N].conf
    string    **Definition**:
    Granting resource permissions using regular expressions. For example, if you enter **^janeway-.*** in the text box, it indicates that the user is authorized to configure all the resources whose names start with **janeway-** in this virtual host.
    **Range**:
    N/A
  vhosts.[N].write
    string    **Definition**:
    Granting resource write permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to write to all resources in this virtual host.
    **Range**:
    N/A
  vhosts.[N].read
    string    **Definition**:
    Granting resource read permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to read all resources in this virtual host.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key": "admin123",
  "secret_key": "**************",
  "vhosts": [
    {
      "conf": "^janeway-.*",
      "read": ".*",
      "vhost": "default",
      "write": ".*"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
