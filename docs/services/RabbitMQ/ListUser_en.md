# ListUser

This API is used to query users of a RabbitMQ AMQP instance.

- Service: RabbitMQ (RabbitMQ)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**
    Instance ID. You can call the API for [querying all instances](ListInstancesDetails.xml) to obtain it. The instance ID is in the response body.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of records on a page.
    **Constraints**:
    N/A
    **Range**:
    0–50
    **Default Value**:
    10.
  --offset
    optional    string    query    **Definition**:
    Query offset.
    **Constraints**:
    N/A
    **Range**:
    ≥ 0
    **Default Value**:
    0.
```

## Examples

```bash
hcloud RabbitMQ ListUser --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  users.[N].access_key
    string    **Definition**:
    Username.
    **Range**:
    N/A
  users.[N].secret_key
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
  users.[N].vhosts.[N].vhost
    string    **Definition**:
    Name of the virtual host to be granted permissions for. Each user can have permissions for multiple virtual hosts.
    **Range**:
    N/A
  users.[N].vhosts.[N].conf
    string    **Definition**:
    Granting resource permissions using regular expressions. For example, if you enter **^janeway-.*** in the text box, it indicates that the user is authorized to configure all the resources whose names start with **janeway-** in this virtual host.
    **Range**:
    N/A
  users.[N].vhosts.[N].write
    string    **Definition**:
    Granting resource write permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to write to all resources in this virtual host.
    **Range**:
    N/A
  users.[N].vhosts.[N].read
    string    **Definition**:
    Granting resource read permissions using regular expressions. For example, if you enter **.*** in the text box, it indicates that the user is authorized to read all resources in this virtual host.
    **Range**:
    N/A
  total
    integer    **Definition**:
    Total number of users.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "users": [
    {
      "access_key": "admin123",
      "secret_key": "**************",
      "vhosts": [
        {
          "conf": ".*",
          "read": ".*",
          "vhost": "default",
          "write": ".*"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
