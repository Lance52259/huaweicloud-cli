# CreateNode

填写设备信息，将设备注册到HiLens专业版控制台上。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --provider
    optional    string    query    服务提供者：ief或hilens，选择设备纳管到不同的平台。不填默认为hilens平台
  --node.name
    required    string    body    设备名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --node.batch
    optional    integer    body    批量注册数量。默认为单设备注册，即batch=1，如果大于1即为批量注册的最大数量。最大上限数量为100000
  --node.description
    optional    string    body    设备描述，最大长度255，不允许^, ~, ＃, $, %, &, *, <, >, (, ), [, ], {, }, ', ", \
  --node.enable_gpu
    optional    boolean    body    是否开启GPU，true表示开启，false表示不开启，默认为false
  --node.enable_npu
    optional    boolean    body    是否开启NPU，true表示开启，false表示不开启，默认为false
  --node.event_validity_period
    optional    integer    body    事件有效时间（单位：分钟）
  --node.iam_user_id
    optional    string    body    子账号ID。当主账号注册设备时，可以指定将设备注册到指定的子账号下面。不填默认为该发起注册行为用户的user_id
  --node.log_configs.[N].component
    optional    string    body    app：应用日志。 system：系统的日志
  --node.log_configs.[N].level
    optional    string    body    系统级日志可配置为/error/warning/info/debug ; 不传会默认为info。
  --node.log_configs.[N].rotate_num
    optional    integer    body    日志rotate个数，默认5，hilens取值范围1-30，ief取值范围1-10
  --node.log_configs.[N].rotate_period
    optional    string    body    日志rotate周期，可选项，只支持ief：daily monthly weekly yearly.
  --node.log_configs.[N].size
    optional    integer    body    应用日志文件大小限制，单位MB，默认50，取值范围10-1000。
  --node.log_configs.[N].type
    optional    string    body    - LTS 将日志发送到云日志服务（Log Tank Service，简称LTS）
    - local 本地日志
  --node.npu_type
    optional    string    body    NPU类型，D310/D910。不填表示为D310类型。
  --node.tags.[N].key
    optional    string    body    标签键，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --node.tags.[N].value
    optional    string    body    标签值，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --node.workspace_id
    optional    string    body    工作空间ID，不填为为主账号/子账号的默认工作空间
```

## 请求示例

1. 执行 `hcloud HiLens CreateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens CreateNode/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node": {
      "batch": 1,
      "description": "value",
      "enable_gpu": true,
      "enable_npu": true,
      "event_validity_period": 1,
      "iam_user_id": "value",
      "log_configs": [
        {
          "component": "value",
          "level": "value",
          "rotate_num": 1,
          "rotate_period": "value",
          "size": 1,
          "type": "value"
        }
      ],
      "name": "value",
      "npu_type": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "workspace_id": "value"
    }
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
hcloud HiLens CreateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    设备ID
  name
    string    设备名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  package
    string    将设备配置和证书文件node.conf/certificate/private_key打成.tar.gz包后用base64编码的字符串。node.conf包含节点信息配置
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "hilens-ff2e579f627549cda552a0b2098ef025",
  "name": "hc_node_1",
  "package": "H4sIAAAAAPOV6......bEnACAAAA=="
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
