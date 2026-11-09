# AddNics

添加网卡。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers/{{instance_id}}/nics`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --instance_id
    required    string    path    边缘实例ID。
  --nic_num
    required    integer    body    待添加网卡数量。
  --security_groups.[N].id
    required    string    body    对象ID，uuid。
  --vpc_id
    required    string    body    虚拟私有云ID。
  --ipv6_bandwidth.id
    optional    string    body    IPv6带宽的ID。
  --ipv6_enable
    optional    boolean    body    是否支持IPv6
    
    取值为true时，标识此网卡支持IPv6。
  --subnet_id
    optional    string    body    子网ID。
    
    当subnet_id提供时，则在该子网下创建nic_num个网卡；
    不输入，则自动分配subnet。
    当添加网卡的VPC为手动规划VPC时，subnet_id必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEC AddNics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC AddNics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ipv6_bandwidth": {
      "id": "string"
    },
    "ipv6_enable": true,
    "nic_num": 0,
    "security_groups": [
      {
        "id": "string"
      }
    ],
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEC AddNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
