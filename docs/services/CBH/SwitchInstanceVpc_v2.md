# SwitchInstanceVpc

切换堡垒机虚拟私有云

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cbs/instance/vpc`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CBH SwitchInstanceVpc/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBH SwitchInstanceVpc/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "network": {
      "private_ip": {
        "floating_ip": "value",
        "ip": "value",
        "slave_ip": "value"
      },
      "public_ip": {
        "id": "value",
        "public_eip": "value"
      },
      "security_groups": [
        {
          "id": "value"
        }
      ],
      "subnet_id": "value",
      "vpc_id": "value"
    },
    "server_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CBH SwitchInstanceVpc/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
