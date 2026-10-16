# UpdateNode

更新设备日志配置，标签以及描述。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud HiLens UpdateNode/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens UpdateNode/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node": {
      "description": "value",
      "enable_gpu": true,
      "enable_npu": true,
      "event_validity_period": 1,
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
      "npu_type": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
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

```bash
hcloud HiLens UpdateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
