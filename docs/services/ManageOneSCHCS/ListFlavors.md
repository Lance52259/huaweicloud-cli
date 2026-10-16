# ListFlavors

调用云服务的规格列表接口，返回规格列表,适用于HCS、NFVI和VMWARE场景


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/product/v3.0/flavor`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --flavor_query_params
    required    string    query    查询各云服务规格的具体参数，用平铺的json字符串表示。例如{"project_id":"168d1b772c014cb3902e91df8abb0d81","cloud_infra_id":"FUSION_CLOUD_cn-global-171"}。
    flavor_query_params参数
    1. flavor_query_params通过传入的筛选参数查询规格列表。
    参数格式为:{"start":"0","limit":"10","filter_vdc":"true","name":"1u1g","ram":"1024","sla_label":"ecs:performancetype=normal"}
    2. flavor_query_params中可支持的参数列表有filter_vdc、start、limit、vdc_level、sla_label、ext_boot_type、vcpu、ram、system_disk_size、volume_size、name。
    3. 当flavor_query_params参数中的filter_vdc为"true"时，接口返回所有规格的id集合。接口响应如下
      {
        "flavor_ids":[
          "072b7141-9c85-435f-b0ce-0bc8ed22533a",
          "0f14b82f-8573-4bd0-aff0-84b4a5a912ea",
          "afd68765-33c9-4b26-9e38-492c13b77b20",
          "cd21d669-efde-4d1e-af7a-470e0915061e"
        ]
      }
  --region_id
    required    string    query    产品所属的Region ID。
  --resource_pool_id
    required    string    query    resourcePoolId。
  --service_id
    required    string    query    serviceId，HSC为nova-ext NFVI为nfviecs VMWARE为vmwareecs
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListFlavors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud ManageOneSCHCS ListFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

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

## 常见错误码

该云服务暂无内置错误码数据。
