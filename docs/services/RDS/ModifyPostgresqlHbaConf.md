# ModifyPostgresqlHbaConf

修改/新增pg_hba.conf文件的单个或多个配置，以priority做唯一标识，priority不存在的新增，存在的修改

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/hba-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例id
  --[N].address
    required    string    body    客户端IP地址。0.0.0.0/0表示允许用户从任意IP地址访问数据库
  --[N].database
    required    string    body    数据库名，除template0，template1的数据库名，多个以逗号隔开
  --[N].method
    required    string    body    认证方式。枚举：reject、md5、scram-sha-256
  --[N].priority
    required    integer    body    优先级，表示配置的先后
  --[N].type
    required    string    body    连接类型，枚举，host、hostssl、hostnossl
  --[N].user
    required    string    body    用户名，all，除内置用户（rdsAdmin, rdsMetric, rdsBackup, rdsRepl, rdsProxy）以外，多个以逗号隔开
  --[N].mask
    optional    string    body    掩码，默认为空字符串
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS ModifyPostgresqlHbaConf --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ModifyPostgresqlHbaConf --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "address": "value",
    "database": "value",
    "mask": "value",
    "method": "value",
    "priority": 1,
    "type": "value",
    "user": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS ModifyPostgresqlHbaConf --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "message": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
