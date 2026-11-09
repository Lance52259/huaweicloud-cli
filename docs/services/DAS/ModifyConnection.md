# ModifyConnection

修改实例连接

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/connections/{{connection_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --is_save_password
    required    boolean    body    是否保存密码
  --password
    required    string    body    密码
  --username
    required    string    body    用户名
  --database_name
    optional    string    body    数据库名称
  --node_ids.[N]
    optional    array<string>    body    节点ID列表
  --port
    optional    integer    body    端口
  --remarks
    optional    string    body    备注
  --sql_record_flag
    optional    boolean    body    SQL记录开关
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ModifyConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ModifyConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "database_name": "test_db",
    "is_save_password": true,
    "node_ids": [
      {}
    ],
    "password": "newpassword",
    "port": 3306,
    "remarks": "updated connection",
    "sql_record_flag": true,
    "username": "root"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ModifyConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
