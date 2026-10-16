# ListQuotas

查询配额

- 云服务：EIP（EIP）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/quotas`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    optional    string    query    功能说明：根据type过滤查询指定类型的配额
    取值范围：vpc，subnet，securityGroup，securityGroupRule，publicIp，vpn，vpngw，vpcPeer，firewall，shareBandwidth，shareBandwidthIP，loadbalancer，listener
```

## 请求示例

```bash
hcloud EIP ListQuotas/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    功能说明：根据type过滤查询指定类型的配额
    取值范围：vpc，subnet，securityGroup，securityGroupRule，publicIp，vpn，vpngw，vpcPeer，firewall，shareBandwidth，shareBandwidthIP
  quotas.resources.[N].used
    integer    功能说明：已创建的资源个数
    取值范围：0~quota数
  quotas.resources.[N].quota
    integer    功能说明：资源的最大配额数
    取值范围：各类型资源默认配额数~Integer最大值
    约束：资源的默认配额数可以修改，而且配额需要提前在底层配置，参考默认配置为：vpc默认5，子网默认100，安全组默认100，安全组规则默认5000，弹性公网IP默认10，vpn默认5，vpngw默认2，vpcPeer默认50，firewall默认200，shareBandwidth默认5，shareBandwidthIP默认20
  quotas.resources.[N].min
    integer    允许修改的配额最小值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "min": 0,
        "quota": 150,
        "type": "vpc",
        "used": 4
      },
      {
        "min": 0,
        "quota": 400,
        "type": "securityGroup",
        "used": 1
      },
      {
        "min": 0,
        "quota": 5000,
        "type": "securityGroupRule",
        "used": 6
      },
      {
        "min": 0,
        "quota": 10,
        "type": "publicIp",
        "used": 2
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
