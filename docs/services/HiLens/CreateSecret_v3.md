# CreateSecret

创建密钥

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/secrets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --provider
    optional    string    query    服务提供者：ief或hilens，选择设备纳管到不同的平台。不填默认为hilens平台
  --secret.name
    required    string    body    密钥名称，以小写英文字母开头，4-64位，可以使用小写英文、数字、中划线（-），不能以中划线结尾。
  --secret.secrets.[N].key
    required    string    body    密钥key，最大长度63个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.secrets.[N].value
    required    string    body    密钥value，每个值最大长度10000个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.tags.[N].key
    required    string    body    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.tags.[N].value
    required    string    body    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --secret.description
    optional    string    body    密钥描述,最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \。
  --workspace_id
    optional    string    body    工作空间ID。默认为default。
```

## 请求示例

1. 执行 `hcloud HiLens CreateSecret/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens CreateSecret/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "secret": {
      "description": "value",
      "name": "value",
      "secrets": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    },
    "workspace_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "provider": "value"
  }
}
```

```bash
hcloud HiLens CreateSecret/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workspace_id
    string    工作空间ID
  secret.id
    string    密钥ID
  secret.name
    string    密钥名称
  secret.description
    string    密钥描述
  secret.project_id
    string    项目ID
  secret.created_at
    string    密钥创建时间
  secret.updated_at
    string    密钥更新时间
  secret.secrets.[N].key
    string    密钥key，最大长度63个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.secrets.[N].value
    string    密钥value，每个值最大长度10000个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.tags.[N].key
    string    标签key，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  secret.tags.[N].value
    string    标签value，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 26,
  "nodes": [
    {
      "active_status": "ACTIVATED",
      "arch": "aarch64",
      "cluster_id": "hilens-cf7d36a328334a7599f4004fe917adcb",
      "cluster_name": "hilens-209",
      "cluster_node_cause": null,
      "cluster_node_state": "RUNNING",
      "cluster_node_type": "cluster_controller",
      "cpu": 16,
      "created_at": "2022-02-16 11:01:23 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 0,
      "host_ips": [
        "10.90.47.209"
      ],
      "id": "hilens-989c34eeaeda4a5380b7d9f2b101f7f1",
      "name": "hilens-209",
      "npu_num": 1,
      "state": "RUNNING",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "INACTIVE",
      "arch": null,
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 0,
      "created_at": "2022-02-16 10:33:05 GMT+08:00",
      "firmware_name": null,
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": null,
      "gpu_num": 0,
      "host_ips": [],
      "id": "hilens-1027a354fd1c4f2b81fba6d6081ce19f",
      "name": "ddp-test111",
      "npu_num": 0,
      "state": "UNCONNECTED",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "INACTIVE",
      "arch": null,
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 0,
      "created_at": "2022-02-13 21:25:32 GMT+08:00",
      "firmware_name": null,
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": null,
      "gpu_num": 0,
      "host_ips": [],
      "id": "hilens-3f665c35ea3b471880c1499e05a3c630",
      "name": "my-test-device",
      "npu_num": 0,
      "state": "UNCONNECTED",
      "tags": {},
      "type": "General x86 Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "ACTIVATED",
      "arch": "aarch64",
      "cluster_id": "hilens-cf7d36a328334a7599f4004fe917adcb",
      "cluster_name": "hilens-209",
      "cluster_node_cause": "exit status 255",
      "cluster_node_state": "FAIL",
      "cluster_node_type": "cluster_controller",
      "cpu": 16,
      "created_at": "2022-02-11 17:07:32 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 0,
      "host_ips": [
        "10.90.47.208"
      ],
      "id": "hilens-4f7ff1e5da1c4051861e50b336efde0b",
      "name": "hilens-208",
      "npu_num": 1,
      "state": "RUNNING",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "ACTIVATED",
      "arch": "x86_64",
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 48,
      "created_at": "2022-02-10 20:44:43 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent_x86",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 3,
      "host_ips": [
        "10.216.139.114"
      ],
      "id": "hilens-e2423376a61e4265a2ffd253a3493b35",
      "name": "egypt-x86-test-114",
      "npu_num": 0,
      "state": "FAIL",
      "tags": {},
      "type": "General x86 Device",
      "upgrade_firmware_version": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
