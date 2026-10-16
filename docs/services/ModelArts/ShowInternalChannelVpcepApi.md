# ShowInternalChannelVpcepApi

该接口用于查询推理VPC访问通道。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/internal-channel-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud ModelArts ShowInternalChannelVpcepApi --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dns_domain_name
    string    页面调用指南展示的访问域名，可用于添加内网DNS解析。
  vpcep_info.[N].vpcep_service_id
    string    VPC访问通道vpcep终端节点服务ID。
  vpcep_info.[N].vpcep_service_name
    string    VPC访问通道vpcep终端节点服务名称。
  vpcep_info.[N].service_port
    integer    VPC访问通道的端口。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dns_domain_name": "xxx.xxx.com",
  "vpcep_info": [
    {
      "service_port": 443,
      "vpcep_service_id": "2275xxxx-c96f-4xxx-820c-c7xxxxxa7899",
      "vpcep_service_name": "cn-nxxxx-x.vpcepname.2275xxxx-c96f-4xxx-820c-c7xxxxxa7899"
    }
  ]
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.0203",
  "error_msg": "Invalid token."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
