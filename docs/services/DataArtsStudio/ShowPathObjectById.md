# ShowPathObjectById

通过目录id获取路径对象。  
通过目录id获取从根目录至当前目录链路上每一层的路径信息。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/service/servicecatalogs/{{catalog_id}}/layerpaths`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间ID，获取方法请参见[实例ID和工作空间ID](dataartsstudio_02_0350.xml)。
  --Dlm-Type
    optional    string    header    数据服务的版本类型，指定SHARED共享版或EXCLUSIVE专享版。
  --catalog_id
    required    string    path    目录编号。
  --limit
    optional    integer    query    limit。
  --offset
    optional    integer    query    offset。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ShowPathObjectById --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowPathObjectById --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "catalog_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ShowPathObjectById --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  paths.[N].catalog_id
    string    目录编号
  paths.[N].name
    string    路径名
  paths.[N].order
    integer    路径层级
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "paths": [
    {
      "catalog_id": "2847131b4d5a26c5bd4bfd9d8f63f577",
      "name": "/demo",
      "order": 3
    },
    {
      "catalog_id": "3847131b4d565657g435536568f635342",
      "name": "/demo2",
      "order": 2
    },
    {
      "catalog_id": "450aa37131b4d5a26c5bcfd9d8f63j653",
      "name": "/demo1",
      "order": 1
    },
    {
      "catalog_id": "0",
      "name": "/",
      "order": 0
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
