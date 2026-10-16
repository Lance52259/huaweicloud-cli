# CreateSecurityGroupRule

创建安全组规则。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/securitygroups/{{security_group_id}}/security-group-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --security_group_id
    required    string    path    安全组ID。
  --cloud_infra_id
    required    string    body    云资源池 ID。
  --security_group_rule.[N].direction
    required    string    body    出入控制方向,当前仅支持入方向。取值范围：
    * 1：出方向（预留）
    * 0：入方向
  --security_group_rule.[N].from_port
    required    string    body    起始端口值
    * 取值范围：0~65535
    * 协议类型为icmp时：必须为protocol字段说明中定义的特定端口值
    * 协议类型为tcp或udp时：取值不能大于to_port的值
    * 协议类型为any时：取值必须为-1
  --security_group_rule.[N].ip_protocol
    required    string    body    协议类型，取值范围：
    * icmp
    * tcp
    * udp 
    * any，表示支持所有协议。
    
    协议类型为icmp时，起始端口值和结束端口值取值范围如下（格式：icmp协议类型名称(from_port, to_port)）：
    * Any(-1, -1)
    * Echo(8, 0)
    * Echo reply(0, 0)
    * Fragment need DF set(3, 4)
    * Host redirect(5, 1)
    * Host TOS redirect(5, 3)
    * Host unreachable(3, 1)
    * Information reply(16, 0)
    * Information request(15, 0)
    * Net redirect(5, 0)
    * Net TOS redirect(5, 2)
    * Net unreachable(3, 0)
    * Parameter problem(12, 0)
    * Port unreachable(3, 3)
    * Protocol unreachable(3, 2)
    * Reassembly timeout(11, 1)
    * Source quench(4, 0)
    * Source route failed(3, 5)
    * Timestamp reply(14, 0)
    * Timestamp request(13, 0)
    * TTL exceeded(11, 0)
  --security_group_rule.[N].ip_ranges
    required    string    body    远端IP地址，和remote_group_id互斥，取值范围：子网格式，或者IP段格式。
    * IPv4示例：子网格式：192.168.5.0/255.255.255.0；IP段格式：192.168.5.0-192.168.5.255
  --security_group_rule.[N].to_port
    required    string    body    结束端口值
    * 取值范围：0~65535
    * 协议类型为icmp时：必须为protocol字段说明中定义的特定端口值
    * 协议类型为tcp或udp时：取值不能小于from_port的值
    * 协议类型为any时：取值必须为-1
  --security_group_rule.[N].allowed_sg_id
    optional    string    body    对端安全组ID和ip_ranges互斥。（预留）
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS CreateSecurityGroupRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateSecurityGroupRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "security_group_rule": [
      {
        "allowed_sg_id": "value",
        "direction": "value",
        "from_port": "value",
        "ip_protocol": "value",
        "ip_ranges": "value",
        "to_port": "value"
      }
    ]
  },
  "path": {
    "security_group_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS CreateSecurityGroupRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "4724276009111655000"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
