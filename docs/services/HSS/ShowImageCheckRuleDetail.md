# ShowImageCheckRuleDetail

查询镜像配置检查项检测报告。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/baseline/check-rule/detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --check_name
    required    string    query    基线名称
  --check_rule_id
    required    string    query    检查项id
  --check_type
    required    string    query    **参数解释** :
    配置检查（基线）的类型,Linux系统支持的基线一般check_type和check_name相同,例如SSH、CentOS 7。 Windows系统支持的基线一般check_type和check_name不相同，例如check_name为Windows的配置检查（基线），它的check_type包含Windows Server 2019 R2、Windows Server 2016 R2等。
    **约束限制** :
    不涉及
    **取值范围** :
    check_type的值可以通过这个接口的返回数据获得：/v5/{project_id}/baseline/risk-configs
    **默认取值** :
    不涉及
  --image_type
    required    string    query    镜像类型，包含如下:
      - private_image : 私有镜像仓库
      - shared_image : 共享镜像仓库
      - local_image : 本地镜像
      - instance_image : 企业镜像
  --standard
    required    string    query    标准类型，包含如下:
      - cn_standard : 等保合规标准
      - hw_standard : 云安全实践标准
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --image_id
    optional    string    query    镜像id
  --image_name
    optional    string    query    镜像名称
  --image_version
    optional    string    query    镜像版本名称
  --instance_id
    optional    string    query    企业仓库实例ID，swr共享版无需使用该参数
  --namespace
    optional    string    query    组织名称（没有镜像相关信息时，表示查询所有镜像）
```

## 请求示例

1. 执行 `hcloud HSS ShowImageCheckRuleDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ShowImageCheckRuleDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_id": "value",
    "check_type": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "namespace": "value",
    "standard": "value"
  }
}
```

```bash
hcloud HSS ShowImageCheckRuleDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  description
    string    检查项描述
  reference
    string    参考
  audit
    string    审计描述
  remediation
    string    修改建议
  check_info_list.[N].check_description
    string    检测用例描述
  check_info_list.[N].current_value
    string    当前结果
  check_info_list.[N].suggest_value
    string    期待结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit": "检查配置文件/etc/pam.d/system",
  "check_info_list": [
    {
      "check_description": "检查配置文件/etc/pam.d/system-auth",
      "current_value": "",
      "suggest_value": "每个文件都配置auth required "
    }
  ],
  "description": "The two options ClientAliveInterval and ClientAliveCountMax control the timeout of SSH sessions. The ClientAliveInterval parameter sets a timeout interval in seconds after which if no data has been received from the client, sshd will send a message through the encrypted channel to request a response from the client. The ClientAliveCountMax parameter sets the number of client alive messages which may be sent without sshd receiving any messages back from the client. For example, if the ClientAliveInterval is set to 15s and the ClientAliveCountMax is set to 3, unresponsive SSH clients will be disconnected after approximately 45s.",
  "reference": "",
  "remediation": "Edit the /etc/ssh/sshd_config file to set the parameter as follows:\nClientAliveInterval 300\nClientAliveCountMax 0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
