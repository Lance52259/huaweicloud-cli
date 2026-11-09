# UpdateNode

更新设备日志配置，标签以及描述。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
  --node.description
    optional    string    body    设备描述，最大长度255，不允许^, ~, ＃, $, %, &, *, <, >, (, ), [, ], {, }, ', ", \
  --node.enable_gpu
    optional    boolean    body    是否开启gpu
  --node.enable_npu
    optional    boolean    body    是否开启npu
  --node.event_validity_period
    optional    integer    body    事件有效时间(单位：分钟)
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
    optional    string    body    npu类型，如果选择开启npu, 可设置类型Ascend 310/ Ascend 710, 如果选择开启gpu，请设置值为null。
  --node.tags.[N].key
    optional    string    body    标签键，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  --node.tags.[N].value
    optional    string    body    标签值，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HiLens UpdateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UpdateNode/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "node": {
      "description": "string",
      "enable_gpu": true,
      "enable_npu": true,
      "event_validity_period": 0,
      "log_configs": [
        {
          "component": "string",
          "level": "string",
          "rotate_num": 0,
          "rotate_period": "string",
          "size": 0,
          "type": "string"
        }
      ],
      "npu_type": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ]
    }
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HiLens UpdateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
