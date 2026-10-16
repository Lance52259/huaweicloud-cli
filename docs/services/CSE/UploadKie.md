# UploadKie

导入kie配置

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/kie/file`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --x-engine-id
    required    string    header    微服务引擎ID。
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --override
    required    string    query    覆盖策略，force 强制覆盖、abort 遇到第一个重复时终止导入后续的kv、skip 跳过重复的key
  --label
    optional    string    query    指定label导入，格式为：{标签key}:{标签value}，如果不填则按body的label导入
  --upload_file
    required    file    formData    导入文件内容的格式必须为键值对映射，例如:{"data":[{"key1":"value1","key2":"value2"}]}}
```

## 请求示例

1. 执行 `hcloud CSE UploadKie --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE UploadKie --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "upload_file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "label": "value",
    "override": "value"
  }
}
```

```bash
hcloud CSE UploadKie --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success.[N].id
    string    配置项的id。
  success.[N].key
    string    配置项的key。
  success.[N].labels
    object    配置项的标签。
  success.[N].value
    string    配置项的值。
  success.[N].value_type
    string    配置项value的类型。
  success.[N].status
    string    配置项的状态。
  success.[N].create_time
    integer    创建时间。
  success.[N].update_time
    integer    更新时间。
  success.[N].create_revision
    integer    创建配置的版本号
  success.[N].update_revision
    integer    修改配置的版本号
  failure.[N].key
    string    配置项的key值
  failure.[N].labels
    object    配置项的labels值
  failure.[N].error_code
    string    导入失败的错误码
  failure.[N].error_message
    string    导入失败的原因
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "error_code": "4xxxxx",
      "error_message": "Invalid parameters",
      "key": "string",
      "labels": {
        "key": "value"
      }
    }
  ],
  "success": [
    {
      "create_revision": 13,
      "create_time": 1623139038,
      "id": "8a9e6a5d-8d65-48fb-a40c-5150c8479da8",
      "key": "string",
      "labels": {
        "key": "value"
      },
      "status": "enabled",
      "update_revision": 13,
      "update_time": 1623139038,
      "value": "string",
      "value_type": "text"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
