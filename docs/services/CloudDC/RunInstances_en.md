# RunInstances

This API is used to create instances in batches. The supported scheduling policies are as follows:
1. Scheduling to selected servers 
2. Random scheduling to idle servers

VPC and AI parameter plane networks can be configured.

This API is asynchronous. The instance creation and startup are not completed immediately. You can call the **ShowInstanceStatus** API to check whether the instance status is **running**. If it is, the instance has been created.
Constraint: The value of **manage_state** for the instances must be **ready**.

- Service: CloudDC (CloudDC)
- API Version: v1
- Request: `POST /v1/{{project_id}}/instances/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --image_id
    required    string    body    The image ID.
  --name
    required    string    body    The hostname of an instance. The value can contain 1 to 63 characters, including letters (case-sensitive), digits, underscores (_), hyphens (-), and periods (.).
  --network_interfaces.[N].subnet_id
    required    string    body    subnet id
  --password
    required    string    body    Default login password for the instance administrator. For Linux, the administrator is **root**. For Windows, the administrator is **Administrator**.
  --vpc_id
    required    string    body    VPC ID
  --description
    optional    string    body    Description of an iMetal Server, which is an empty character string by default.
  --max_count
    optional    integer    body    The maximum number of instances that can be started. The system tries to start the maximum number of instances. However, the actual number of instances to be started is between **min_count** and **max_count**.
  --metadata.{*}
    optional    string    body    Metadata for creating an iMetal instance.
    
    You can use metadata to customize key-value pairs.
    
    Note:
    If the metadata contains sensitive data, take appropriate measures to protect the sensitive data, for example, restricting the access scope and encrypting the data.
    A maximum of 10 key-value pairs can be injected.
    A metadata key consists of 1 to 255 characters, including only uppercase letters, lowercase letters, , digits, spaces, hyphens (-), underscores (_), colons (:), and decimal points (.).
    A metadata value consists of a maximum of 255 characters.
  --min_count
    optional    integer    body    The minimum number of instances that must be started. If the number of actually started instances cannot meet the requirement, the entire request fails (in this case, no instances will be started).
  --placement.server_id_set.[N]
    optional    array<string>    body    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CloudDC RunInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudDC RunInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "image_id": "0b982ae2-a5cc-4a3f-94d8-735d0b724f88",
    "max_count": 2,
    "metadata": {
      "{*}": "value"
    },
    "min_count": 1,
    "name": "test-name",
    "network_interfaces": [
      {
        "subnet_id": "696e4af7-e788-4dda-9866-61dcd30e0b88"
      }
    ],
    "password": "Qwe@123asda",
    "placement": {
      "server_id_set": [
        {}
      ]
    },
    "vpc_id": "60fb5ecb-d56b-4249-9e2c-6dff116c2988"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CloudDC RunInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  instances.[N].id
    string    A universally unique identifier (UUID) is a 128-bit number. It is typically represented as 32 hexadecimal characters and divided into five groups that are separated by hyphens. The format is as follows:
    
    xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
    Specifically,
    
    Each x is a hexadecimal digit (0-9 or a-f).
    The lengths of the five groups are 8 bits, 4 bits, 4 bits, 4 bits, and 12 bits, respectively.
    To match UUIDs in this format, you can use the following regular expression:
    
    regex
    ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
```

## Output Examples

### Successful response example (HTTP 202)

```json
"string"
```
### Error response example (HTTP 400)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
