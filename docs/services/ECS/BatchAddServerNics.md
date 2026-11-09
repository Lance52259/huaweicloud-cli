# BatchAddServerNics

给云服务器添加一张或多张网卡。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/cloudservers/{{server_id}}/nics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
  --nics.[N].efi_enable
    optional    boolean    body    使能网卡的vRoCE能力，只支持从网卡，主网卡不支持。
  --nics.[N].ip_address
    optional    string    body    IP地址，无该参数表示自动分配IP地址。
  --nics.[N].ipv6_bandwidth.id
    optional    string    body    IPv6带宽的ID。
  --nics.[N].ipv6_enable
    optional    boolean    body    是否支持ipv6。
    
    取值为true时，标识此网卡支持ipv6。
  --nics.[N].port_id
    optional    string    body    网卡ID，UUID格式。 当该字段不为空时，表示挂载指定的网卡。port_id和subnet_id不能同时为空。
    网卡ID可以从虚拟私有云的“查询端口列表”章节查询到。
    约束：
    网卡状态必须为DOWN。
    网卡的vpcid必须和传入的vpcid一致。
    当port_id和subnet_id同时存在的时候，优先使用port_id。当选择port_id不为空时，代表此时使用的是弹性网卡，此时security_groups和ip_address等参数不生效。
  --nics.[N].security_groups.[N].id
    optional    string    body    安全组ID。
  --nics.[N].subnet_id
    optional    string    body    云服务器添加网卡的信息。
    
    需要指定云服务器所属虚拟私有云下已创建的网络（network）的ID，UUID格式。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ECS BatchAddServerNics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS BatchAddServerNics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "nics": [
      {
        "efi_enable": true,
        "ip_address": "1.1.1.1",
        "ipv6_bandwidth": {
          "id": "string"
        },
        "ipv6_enable": true,
        "port_id": "",
        "security_groups": [
          {
            "id": "string"
          }
        ],
        "subnet_id": "d32019d3-bc6e-4319-9c1d-6722fc136a23"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS BatchAddServerNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "70a599e0-31e7-49b7-b260-868f441e862b"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
