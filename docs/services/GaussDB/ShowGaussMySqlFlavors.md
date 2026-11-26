# ShowGaussMySqlFlavors

获取指定数据库引擎版本对应的规格信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/flavors/{{database_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --database_name
    required    string    path    数据库引擎名称。
  --availability_zone_mode
    required    string    query    规格的可用区模式，现在仅支持"single"、"multi"，不区分大小写。
  --spec_code
    optional    string    query    规格编码。
  --version_name
    optional    string    query    数据库版本号，目前仅支持兼容MySQL 8.0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowGaussMySqlFlavors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowGaussMySqlFlavors --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "database_name": "value",
    "project_id": "value"
  },
  "query": {
    "availability_zone_mode": "value",
    "spec_code": "value",
    "version_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowGaussMySqlFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "flavors": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "id": "3169caaf-6c2f-41d5-aadd-c8fc3d83597e",
      "instance_mode": "Cluster",
      "ram": "16",
      "spec_code": "gaussdb.mysql.xlarge.x86.4",
      "type": "x86",
      "vcpus": "4",
      "version_name": "8.0"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
