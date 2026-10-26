# ShowEndpointStatus

查询每个主机的终端节点的创建状态。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/host-management/vpc-endpointes/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list.[N]
    optional    array<string>    body    主机id
  --vpc_id_list.[N]
    optional    array<string>    body    VpcId
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ShowEndpointStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowEndpointStatus --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "host_id_list": [
      {}
    ],
    "vpc_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ShowEndpointStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].host_id
    string    **参数解释**:
    服务器ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].public_ip.[N]
    array<string>    **参数解释**:
    弹性公网IP地址
  data_list.[N].private_ip.[N]
    array<string>    **参数解释**:
    私有IP地址
  data_list.[N].status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    字符长度1-128位
  data_list.[N].vpc_id
    string    **参数解释**:
    Vpc标识Id
    **取值范围**:
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "host_id": "12336789",
      "host_name": "name",
      "private_ip": [
        "1.1.1.2"
      ],
      "public_ip": [
        "1.1.1.1"
      ],
      "status": "test_status",
      "vpc_id": "789-1111111"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
