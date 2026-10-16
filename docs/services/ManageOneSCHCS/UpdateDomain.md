# UpdateDomain

修改租户。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/domains/85251d1f2ced4bda8d84ca62eeb2bbb0"
```
|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致,不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/domains/{{domain_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户 ID
  --domain.description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --domain.extra.manager
    optional    string    body    业务主管。
  --domain.ldap_id
    optional    string    body    身份提供商标识，当third_type非0时必填。
  --domain.mfa_status
    optional    boolean    body    租户双因素认证状态，true：开启，false：关闭。
  --domain.name
    optional    string    body    租户名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、特殊字符（!@$^-_=+[{}]:,./?~#*;|）组成，且不能以数字、"op_"、"shadow_"开头。
  --domain.third_type
    optional    string    body    租户认证类型，0：本地认证，1：SAML认证，2：LDAP认证，5：CAS认证，6：OAuth认证。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS UpdateDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateDomain --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "domain": {
      "description": "value",
      "extra": {
        "manager": "value"
      },
      "ldap_id": "value",
      "mfa_status": true,
      "name": "value",
      "third_type": "value"
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务暂无内置错误码数据。
