# SwitchInstanceVpc

切换堡垒机虚拟私有云

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cbs/instance/vpc`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --network.security_groups.[N].id
    required    string    body    云堡垒机实例安全组ID，字母数字下划线连接符组成。
  --network.subnet_id
    required    string    body    子网ID，字母数字下划线连接符组成。
  --network.vpc_id
    required    string    body    待创建云服务器所属虚拟私有云（简称VPC），需要指定已创建VPC的ID，UUID格式。
    
    VPC的ID可以从控制台或者参考《虚拟私有云接口参考》的“查询VPC”章节获取。
    
    例如：03211ecf-xxxx-4306-xxxx-6e939bfxxxxx
  --server_id
    required    string    body    需要切换vpc的实例id
  --network.private_ip.floating_ip
    optional    string    body    浮动IP地址。
  --network.private_ip.ip
    optional    string    body    私网IP地址。
  --network.private_ip.slave_ip
    optional    string    body    备机私网IP地址。
  --network.public_ip.id
    optional    string    body    弹性IP和EIP只能有一个，弹性IP或EIP的ID。
  --network.public_ip.public_eip
    optional    string    body    弹性IP地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBH SwitchInstanceVpc/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH SwitchInstanceVpc/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "network": {
      "private_ip": {
        "floating_ip": "string",
        "ip": "string",
        "slave_ip": "string"
      },
      "public_ip": {
        "id": "string",
        "public_eip": "string"
      },
      "security_groups": [
        {
          "id": "string"
        }
      ],
      "subnet_id": "string",
      "vpc_id": "string"
    },
    "server_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBH SwitchInstanceVpc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
