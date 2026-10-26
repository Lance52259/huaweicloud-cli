# CreateDomain

创建租户。

curl命令调用示例:
```
curl -v -H "Content-Type:application/json" -X POST -d "{json}" "https://{endpoint}/rest/vdc/v3.0/domains"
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
- 请求方式：`POST /rest/vdc/v3.0/domains`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain
    required    object    body    创建租户请求体。
  --domain.name
    required    string    body    租户名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、特殊字符（!@$^-_=+[{}]:,./?~#*;|）组成，且不能以数字、"op_"、"shadow_"开头。
  --domain.description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --domain.extra.manager
    optional    string    body    业务主管。
  --domain.ldap_id
    optional    string    body    身份提供商标识，当third_type非0时必填。
  --domain.mfa_status
    optional    boolean    body    租户双因素认证状态，true：开启，false：关闭。
  --domain.tags.[N].key
    optional    string    body    标签key。
  --domain.tags.[N].value
    optional    string    body    标签value。
  --domain.third_type
    optional    string    body    租户认证类型，0：本地认证，1：SAML认证，2：LDAP认证，5：CAS认证，6：OAuth认证。
  --domain.type
    optional    string    body    租户类型。DEFAULT：普通租户，AGENCY：代维租户，MANAGE：管理租户，SYSTEM：系统租户。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS CreateDomain --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS CreateDomain --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "third_type": "value",
      "type": "value"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS CreateDomain --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "domain": {
    "create_at": "2023-10-25T15:30:00Z",
    "create_user": "admin",
    "description": "This is a test tenant.",
    "extra": {
      "manager": "xxx"
    },
    "id": "e19554e8fe4d426f9fd4566e07bceb70",
    "ldap_id": "",
    "mfa_status": false,
    "name": "example_tenant",
    "status": "0",
    "tags": [
      {
        "name": "tag1"
      }
    ],
    "third_type": "0",
    "type": "DEFAULT",
    "update_at": "2023-10-25T15:30:00Z",
    "update_user": "admin"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
