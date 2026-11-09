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
      "description": "accelerator description",
      "enterprise_project_id": "0aad99bc-f5f6-4f78-8404-c598d76b0ed2",
      "ip_sets": [
        {
          "area": "OUTOFCM",
          "ip_type": "IPV4"
        }
      ],
      "name": "accelerator1",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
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

Successful response (HTTP 201) fields:

```text
  accelerator.id
    string    Specifies the global accelerator ID.
  accelerator.name
    string    Specifies the global accelerator name. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
  accelerator.description
    string    Specifies the description about the global accelerator. The value can contain 0 to 255 characters. The following characters are not allowed: <>
  accelerator.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  accelerator.ip_sets.[N].ip_type
    string    The IP address type.
    Value range: **IPV4** and **IPV6**
  accelerator.ip_sets.[N].ip_address
    string    Specifies the IP address.
  accelerator.ip_sets.[N].area
    string    Specifies the acceleration area. The value can be one of the following:
    - **OUTOFCM**: Outside the Chinese mainland
    - **CM**: Chinese mainland
  accelerator.created_at
    string    Specifies when the global accelerator was created.
  accelerator.updated_at
    string    Specifies when the global accelerator was updated.
  accelerator.domain_id
    string    Specifies the tenant ID.
  accelerator.enterprise_project_id
    string    Specifies the enterprise project ID of the tenant.
  accelerator.flavor_id
    string    Specifies the specification ID.
  accelerator.frozen_info.status
    integer    Specifies the status of a cloud service or resource. The value can be one of the following:
    - **0**: unfrozen/normal (The cloud service will recover after being unfrozen.)
    - **1**: frozen (Resources and data will be retained, but the cloud service cannot be used.)
    - **2**: deleted/terminated (Both resources and data will be cleared.)
  accelerator.frozen_info.effect
    integer    Specifies the status of the resource after being frozen. The value can be one of the following:
    - **1** (default): The resource is frozen and can be released.
    - **2**: The resource is frozen and cannot be released.
    - **3**: The resource is frozen and cannot be renewed.
  accelerator.frozen_info.scene.[N]
    array<string>    Specifies the service scenarios. The value can be one of the following:
    - **ARREAR**: The cloud service is in arrears, including expiration of yearly/monthly resources and fee deduction failure of pay-per-use resources.
    - **POLICE**: The cloud service is frozen for public security.
    - **ILLEGAL**: The cloud service is frozen due to violation of laws and regulations.
    - **VERIFY**: The cloud service is frozen because the user fails to pass the real-name authentication.
    - **PARTNER**: A partner freezes their customer's resources.
  accelerator.tags.[N].key
    string    The tag key.
    - A key can contain 1 to 128 characters. It cannot be left blank.
    - A key can contain UTF-8 letters, digits, spaces, and the following characters _.:=+-@
    - Do not enter a tag key starting with **_sys_**. Tag keys starting with **_sys_** are system tags.
  accelerator.tags.[N].value
    string    The tag value.
    - A value can contain 0 to 255 characters.
    - A value can contain UTF-8 letters, digits, spaces, and the following characters _.:/=+-@
    - The tag value can be empty or null.
  request_id
    string    Specifies the request ID.
```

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
