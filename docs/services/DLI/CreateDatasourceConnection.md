# CreateDatasourceConnection

该API用于创建与其他服务的经典型跨源连接。
说明：
如果需要了解Console界面的使用方法，可参考经典型跨源连接。
系统default队列不支持创建跨源连接。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v2.0/{{project_id}}/datasource-connection`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    连接名称。
  --network_id
    required    string    body    对应服务的子网网络ID，即为需要建立连接的服务所在的子网。
  --security_group_id
    required    string    body    用户指定安全组ID，即为需要建立连接的服务所在的安全组。
  --service
    required    string    body    服务名称，目前为CloudTable.OpenTSDB/CloudTable，MRS.OPENTSDB，DWS，RDS，CSS。
    说明：
    大小写不敏感。
  --url
    required    string    body    对应服务对外提供的访问url。长度不能超过512个字符。
  --tags.[N].key
    optional    string    body    参数解释:  键 示例: key
    约束限制:  长度大于等于1且小于等于128
    取值范围: 无
    默认取值: 无
  --tags.[N].value
    optional    string    body    参数解释:  值 示例: value
    约束限制:  长度大于等于1且小于等于255
    取值范围: 无
    默认取值: 无
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI CreateDatasourceConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI CreateDatasourceConnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "test1",
    "network_id": "e83ba67d-e812-42d3-908d-6ea0b2cc5ecb",
    "security_group_id": "a07ab107-a4ad-4835-ad09-08a2f2efccdb",
    "service": "ct",
    "tags": [
      {
        "key": "key",
        "value": "value"
      }
    ],
    "url": "cloudtable-8636-zk2-ldQklrNa.mycloudtable.com:2181,cloudtable-8636-zk3-N9EEH4mI.mycloudtable.com:2181,cloudtable-8636-zk1-78Lt0l8L.mycloudtable.com:2181"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI CreateDatasourceConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  connection_id
    string    连接ID，用于标识跨源连接的UUID。
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "connection_id": "string",
  "is_success": true,
  "message": "\"\""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
