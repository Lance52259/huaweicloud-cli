# BatchDeleteInstances

批量删除多个缓存实例。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DCS BatchDeleteInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS BatchDeleteInstances --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS BatchDeleteInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
