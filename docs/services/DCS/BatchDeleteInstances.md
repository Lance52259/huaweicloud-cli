# BatchDeleteInstances

批量删除多个缓存实例。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --all_failure
    optional    boolean    query    是否批量删除创建失败的缓存实例。取值如下：
    - true，表示删除租户所有创建失败的缓存实例，此时请求参数instances可为空；
    - false或者其他值，表示删除instances参数数组中指定的缓存实例。
  --instances.[N]
    optional    array<string>    body    实例的ID列表。
    
    仅当URI中参数all_failure值为“false”或者其他值时，才需要配置该参数。
```

## 请求示例

1. 执行 `hcloud DCS BatchDeleteInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS BatchDeleteInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instances": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "all_failure": true
  }
}
```

```bash
hcloud DCS BatchDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].result
    string    操作结果，取值有success或failed。
  results.[N].instance
    string    缓存实例ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "instance": "54602a9d-5e22-4239-9123-77e350df4a34",
      "result": "success"
    },
    {
      "instance": "7166cdea-dbad-4d79-9610-7163e6f8b640",
      "result": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
