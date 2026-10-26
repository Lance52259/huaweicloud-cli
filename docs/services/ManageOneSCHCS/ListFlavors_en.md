# ListFlavors

Query the flavor list of a cloud service,use for HCS, NFVI, and VMWARE scenarios.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/product/v3.0/flavor`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates the language used when the operation is performed. The value can be zh-cn (Chinese) or en-us (English).
  --flavor_query_params
    required    string    query    Indicates the parameters for querying the flavor list of each cloud service,the value is a JSON character string in tile mode.For example {"project_id":"168d1b772c014cb3902e91df8abb0d81","cloud_infra_id":"FUSION_CLOUD_cn-global-171"}.
    flavor_query_params:
    1. flavor_query_params is used to query the flavor list based on the input filtering parameters.
    Parameter format: {"start":"0","limit":"10","filter_vdc":"true","name":"1u1g","ram":"1024","sla_label":"ecs:performancetype=normal"}
    2. flavor_query_params supports the following parameters: filter_vdc, start, limit, vdc_level, sla_label, ext_boot_type, vcpu, ram, system_disk_size, volume_size, and name.
    3. If filter_vdc in flavor_query_params is set to true, the IDs of all flavors are returned. API response example:
    {
        "flavor_ids": [
            "072b7141-9c85-435f-b0ce-0bc8ed22533a",
            "0f14b82f-8573-4bd0-aff0-84b4a5a912ea",
            "afd68765-33c9-4b26-9e38-492c13b77b20",
            "cd21d669-efde-4d1e-af7a-470e0915061e"
        ]
    }
  --region_id
    required    string    query    Indicates the region ID.
  --resource_pool_id
    required    string    query    Indicates the resourcePool ID.
  --service_id
    required    string    query    The service ID, HSC indicates nova-ext, NFVI indicates nfviecs,VMWARE indicates vmwareecs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "flavor_query_params": "value",
    "region_id": "value",
    "resource_pool_id": "value",
    "service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": "[{\"flavor_id\":\"9db25a72-dda6-466e-9243-6f11e1817595\",\"flavor_name\":\"ECS_2020\",\"vcpus\":2,\"ram\":10240,\"system_disk_size\":\"\",\"ext_boot_type\":\"Volume\",\"server_type\":\"hw:numa_nodes\",\"volume_size\":null,\"sla_labels\":[{\"label_key\":\"hw:cpu_realtime\",\"label_value\":\"no\"},{\"label_key\":\"hw:cpu_model\",\"label_value\":\"\"},{\"label_key\":\"resource_type\",\"label_value\":\"\u003call-in-list\u003e IOoptimized\"},{\"label_key\":\"hw:cpu_policy\",\"label_value\":\"dedicated\"},{\"label_key\":\"capabilities:cpu_info:arch\",\"label_value\":\"x86_64\"},{\"label_key\":\"trust:trusted_host\",\"label_value\":\"false\"},{\"label_key\":\"ecs:performancetype\",\"label_value\":\"normal\"},{\"label_key\":\"ecs:virtualization_env_types\",\"label_value\":\"CloudCompute\"},{\"label_key\":\"hw:mem_page_size\",\"label_value\":\"1048576\"},{\"label_key\":\"hw:cpu_mode\",\"label_value\":\"aggregate\"},{\"label_key\":\"hw:cpu_thread_policy\",\"label_value\":\"prefer\"},{\"label_key\":\"hw:numa_nodes\",\"label_value\":\"1\"}],\"ephemeral\":\"0\",\"swap\":\"\",\"cpu_shares\":null,\"cpu_limit\":null,\"cpu_reserve\":null,\"cpu_policy\":\"dedicated\",\"cpu_thread_policy\":\"prefer\",\"cpu_realtime\":\"no\",\"numa_nodes\":\"1\",\"mem_page_size\":\"1024\",\"flavor_type\":\"virtual\",\"all_visible\":true,\"custom_sla_labels\":[],\"availability_zone\":[\"KVM_AZ\"]}]",
  "ram_set": [
    1024
  ],
  "system_disk_size_set": [],
  "total": 1,
  "vcpu_set": [
    1
  ],
  "volume_size_set": []
}
```

## Common Error Codes

No built-in error code data for this service.
