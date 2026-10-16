# CreateHostGroup

创建主机组

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v3/{{project_id}}/lts/host-group`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_group_name
    required    string    body    主机组名称
  --host_group_type
    required    string    body    主机组类型。windows：windows类型，linux：linux类型
  --agent_access_type
    optional    string    body    **参数解释：**
    主机组类型。支持两种主机组类型，分别为IP类型和LABEL类型。
    **约束限制：**
    不涉及
    **取值范围：**
    - IP
    - LABEL
    **默认取值：**
    IP。
  --host_group_tag.[N].key
    optional    string    body    标签Key
  --host_group_tag.[N].value
    optional    string    body    标签Value
  --host_id_list.[N]
    optional    array<string>    body    主机组ID列表。主机类型必须与主机组类型一致
  --labels.[N]
    optional    array<string>    body    **参数解释：**
    自定义标识。主机组类型为LABEL类型，该字段必填。
    **约束限制：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud LTS CreateHostGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateHostGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agent_access_type": "value",
    "host_group_name": "value",
    "host_group_tag": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "host_group_type": "value",
    "host_id_list": [
      {}
    ],
    "labels": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud LTS CreateHostGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1635149410332,
  "host_group_id": "598c77aa-c69b-42f0-8cb8-983178ad5b38",
  "host_group_name": "devspore_app_dzhou1",
  "host_group_tag": [
    {
      "key1": "xxx",
      "value1": "xxx"
    },
    {
      "key2": "xxx",
      "value2": "xxx"
    }
  ],
  "host_group_type": "linux",
  "host_id_list": [
    "dc1dab7e-b045-4e77-bda4-914d083d1bf7",
    "xxxxx"
  ],
  "update_time": 1635149410332
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LTS.1807",
  "error_msg": "Invalid host group id"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
