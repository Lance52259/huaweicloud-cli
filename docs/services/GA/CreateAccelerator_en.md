# CreateAccelerator

This API is used to create a global accelerator.

- Service: GA (GA)
- API Version: v1
- Request: `POST /v1/accelerators`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --accelerator.enterprise_project_id
    required    string    body    Specifies the enterprise project ID of the tenant. The value is **0** or a string that contains a maximum of 36 characters in UUID format with hyphens (-). **0** indicates the default enterprise project.
  --accelerator.ip_sets.[N].area
    required    string    body    Specifies the acceleration area. The value can be one of the following:
    - **OUTOFCM**: Outside the Chinese mainland
    - **CM**: Chinese mainland
  --accelerator.ip_sets.[N].ip_type
    required    string    body    Specifies the IP address version. The value can be **IPv4** or **IPv6**.
  --accelerator.name
    required    string    body    Specifies the global accelerator name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  --accelerator.description
    optional    string    body    Specifies the description about the global accelerator. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  --accelerator.tags.[N].key
    optional    string    body    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  --accelerator.tags.[N].value
    optional    string    body    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA CreateAccelerator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA CreateAccelerator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "accelerator": {
      "description": "value",
      "enterprise_project_id": "value",
      "ip_sets": [
        {
          "area": "value",
          "ip_type": "value"
        }
      ],
      "name": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA CreateAccelerator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "accelerator": {
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "accelerator description",
    "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
    "flavor_id": "00000000-0000-0000-0000-000000000000",
    "frozen_info": {
      "effect": 1,
      "scene": [
        "ARREAR",
        "POLICE"
      ],
      "status": 2
    },
    "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
    "ip_sets": [
      {
        "area": "OUTOFCM",
        "ip_address": "208.188.100.1",
        "ip_type": "IPV4"
      }
    ],
    "name": "acceleratorName",
    "status": "ACTIVE",
    "tags": [
      {
        "key": "tagKey",
        "value": "tagValue"
      }
    ],
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "915a14a6-867b-4af7-83d1-70efceb146f9"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
