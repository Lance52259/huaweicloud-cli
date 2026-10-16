# UpdateInstanceCrossVpcIp

修改实例跨VPC访问的内网IP。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/crossvpc/modify`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --advertised_ip_contents.{*}
    required    string    body    用户自定义的advertised_ip_contents键值对。
    
    键是listeners IP。
    
    值是advertised.listeners IP，或者域名。
    
    > IP修改未修改项也需填上。
```

## 请求示例

```bash
hcloud Kafka UpdateInstanceCrossVpcIp --cli-profile=profileName --project_id=value --instance_id=value --advertised_ip_contents.{*}=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    **参数解释**：
    修改跨VPC访问结果。
    **取值范围**：
    - true：修改跨VPC访问成功。
    - false：修改跨VPC访问失败。
  results.[N].advertised_ip
    string    **参数解释**：
    advertised.listeners IP/域名。
    **取值范围**：
    不涉及。
  results.[N].success
    boolean    **参数解释**：
    修改broker跨VPC访问的状态。
    **取值范围**：
    - true：修改broker跨VPC访问成功。
    - false：修改broker跨VPC访问失败。
  results.[N].ip
    string    **参数解释**：
    listeners IP。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "advertised_ip": "192.168.197.38",
      "ip": "192.168.197.36",
      "success": true
    },
    {
      "advertised_ip": "192.168.190.11",
      "ip": "192.168.190.11",
      "success": true
    },
    {
      "advertised_ip": "192.168.245.247",
      "ip": "192.168.245.246",
      "success": true
    }
  ],
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
