# ListResourceUnderNode

This API is used to query the resource list of a node.

- Service: AOM (AOM)
- API Version: v3
- Request: `POST /v1/resource/{{rf_resource_type}}/type/{{type}}/ci-relationships`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --rf_resource_type
    required    string    path    Cloud service resource, which is the same as provider of Resource Management Service (RMS).
  --type
    required    string    path    Cloud service resource type, which is the same as type of RMS.
  --ci_type
    required    string    body    Node type. Options: application, sub_application, component, and environment.
  --ci_id
    optional    string    body    Node ID list. If both ci_ids and ci_id are specified, ci_ids will be used. They cannot be empty at the same time. However, batch application query is not supported.
  --ci_ids.[N]
    optional    array<string>    body    Node ID list. If both ci_ids and ci_id are specified, ci_ids will be used. They cannot be empty at the same time.
  --ci_region
    optional    string    body    Region associated with the environment. If this parameter is left blank, it represents all regions.
  --ci_relationships
    optional    boolean    body    Whether to return the topology tree. Default: false. true: The topology will be returned, but the performance will be affected. false: No topology will be returned, and the performance will not be affected.
  --keywords.{*}
    optional    string    body    Keywords for fuzzy search. Options: NAME and RESOURCE_ID.
  --limit
    optional    integer    body    Maximum number of records that can be returned. This parameter can be empty. If its value is less than 1 or greater than 100, the default value 100 will be used.
  --marker
    optional    string    body    Pagination marker, which is the ID of the last record on the previous page.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM ListResourceUnderNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM ListResourceUnderNode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ci_id": "string",
    "ci_ids": [
      {}
    ],
    "ci_region": "string",
    "ci_relationships": true,
    "ci_type": " \"ci_type\": \"environment\"",
    "keywords": {
      "{*}": "value"
    },
    "limit": 0,
    "marker": "string"
  },
  "path": {
    "rf_resource_type": "value",
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM ListResourceUnderNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<object>    Data displayed during page query.
  page_info
    object    Pagination information.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "addresses": [
        {
          "host_ip": "117.1.0.1",
          "ip_type": "fixed",
          "ip_version": 4,
          "mac": null
        },
        {
          "host_ip": "179.1.0.1",
          "ip_type": "floating",
          "ip_version": 4,
          "mac": null
        }
      ],
      "agent_state": "UNINSTALLED",
      "cloud_vendors": "His",
      "env_ids": [
        "63c2195e9da846258b113205184b2b53"
      ],
      "id": "7015d303a8454f49a289dd47ada4b60c",
      "resource_id": "aom_7015d303a8454f49a289dd47ada4b60c",
      "resource_name": "luban121000000333",
      "resource_region": "xxx",
      "status": "ACTIVE",
      "topology": [
        {
          "app_id": "07f6836530e24efdab068aacef933d4b",
          "app_name": "test91",
          "component_id": "b218263a62554ad6aa976908e4990cf3",
          "component_name": "Component 99",
          "env_id": "63c2195e9da846258b113205184b2b53",
          "env_name": "Environment 22",
          "env_region": "xxx",
          "os_type": "LINUX",
          "sub_app_id": "b554711fb4774bf98cfbdfa955a2d640",
          "sub_app_name": "sub-888"
        }
      ],
      "vpc_id": " 6681507e-779e-4d0d-9421-5df07b95cca6 "
    },
    {
      "addresses": [
        {
          "host_ip": "1.3.4.5",
          "ip_type": "fixed",
          "ip_version": 4,
          "mac": null
        }
      ],
      "agent_state": "UNINSTALLED",
      "cloud_vendors": "His",
      "env_ids": [
        "63c2195e9da846258b113205184b2b53"
      ],
      "id": "2c6fd895c88742559f2fd6c57817cf93",
      "resource_id": "aom_2c6fd895c88742559f2fd6c57817cf93",
      "topology": [
        {
          "app_id": "07f6836530e24efdab068aacef933d4b",
          "app_name": "test91",
          "component_id": "b218263a62554ad6aa976908e4990cf3",
          "component_name": "Component 99",
          "env_id": "63c2195e9da846258b113205184b2b53",
          "env_name": "Environment 22",
          "env_region": "xxx",
          "os_type": "LINUX",
          "sub_app_id": "b554711fb4774bf98cfbdfa955a2d640",
          "sub_app_name": "sub-888"
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
