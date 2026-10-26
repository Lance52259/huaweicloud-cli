# ListStorageTypes

查询数据库磁盘类型。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/storage-type/{{database_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --database_name
    required    string    path    数据库引擎。支持的引擎如下，不区分大小写：
    MySQL
    PostgreSQL
    SQLServer
  --version_name
    required    string    query    数据库版本号。
  --ha_mode
    optional    string    query    主备模式：
    single：单机模式。
    ha：主备模式。
    replica：只读模式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ListStorageTypes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListStorageTypes --skeleton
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
    "ha_mode": "value",
    "version_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ListStorageTypes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dsspool_info": [
    {
      "az_name": "az1xahz",
      "dsspool_id": "f5f84ed7-6f19-4bd4-99d7-b450ad6cc4df",
      "dsspool_status": "available",
      "dsspool_volume_type": "ULTRAHIGH",
      "free_capacity_gb": 150
    }
  ],
  "storage_type": [
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "COMMON"
    },
    {
      "az_status": {
        "az1": "normal",
        "az2": "normal"
      },
      "name": "ULTRAHIGH"
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
