# ListConfigMaps

查询配置项列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/configmaps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --limit
    optional    string    query    每页显示的条目数量，取值范围1~1000，默认为1000
  --name
    optional    string    query    配置项名称，模糊匹配
  --offset
    optional    string    query    查询的起始位置，取值范围为非负整数，默认为0
```

## 请求示例

1. 执行 `hcloud IEF ListConfigMaps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListConfigMaps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

```bash
hcloud IEF ListConfigMaps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configmaps.[N].id
    string    配置项ID
  configmaps.[N].name
    string    配置项名称
  configmaps.[N].description
    string    配置项描述
  configmaps.[N].configs.{*}
    string    配置项键列表
  configmaps.[N].project_id
    string    项目ID
  configmaps.[N].created_at
    string    创建时间
  configmaps.[N].updated_at
    string    更新时间
  count
    integer    满足条件的个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configmaps": [
    {
      "configs": {
        "key1": "val1",
        "key3": "val3"
      },
      "created_at": "2018-07-16T13:41:25.347335",
      "description": "this is a test cm2",
      "id": "12ns9eb6cc0d49a0941df2f31283mds8 ",
      "name": "test-cm",
      "project_id": "d16e6eb6cc0d49a0941df2f31285757a",
      "updated_at": "2018-07-19T13:41:25.347335"
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
