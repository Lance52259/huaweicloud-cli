# ExportInstanceInfos

导出实例信息

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --user_defined_columns.[N]
    required    array<string>    body    **参数解释**:
      导出字段列表。
    **约束限制**:
      不涉及。
    **取值范围**:
      - name：实例名称
      - id：实例ID
      - alias：实例备注
      - editionMode：产品类型
      - haModel：实例类型
      - deployMode：部署形态
      - engine：数据库引擎版本
      - hotfixVersions：已升级热补丁
      - instanceStatus：实例状态
      - payModel：计费模式
      - targetEngineVersion：目标版本
      - flavor：性能规格
      - availableZones：可用区
      - privateIp：内网地址
      - dnsName：DNS
      - ipv6：IPv6地址
      - dbPort：数据库端口
      - publicIp：弹性公网IP
      - createAt：创建时间
      - volumeType：存储空间类型
      - volumeSize：存储空间大小
      - vpcName：虚拟私有云名称
      - vpcId：虚拟私有云ID
      - securityGroupName：安全组
      - enterpriseProjectName：企业项目
    
    **默认取值**:
      不涉及。
  --instance_list.[N]
    optional    array<string>    body    **参数解释**:
      实例id列表。
    **约束限制**:
      不涉及。
    **取值范围**:
      不涉及
    **默认取值**:
      不涉及。
  --language
    optional    string    body    **参数解释**:
      语言。
    **约束限制**:
      不涉及。
    **取值范围**:
      - zh-cn 
      - en-us
    
    **默认取值**:
      zh-cn
  --time_zone
    optional    string    body    **参数解释**:
      时区。
    **约束限制**:
      不涉及。
    **取值范围**:
      - +08:00
    
    **默认取值**:
      +08:00
```

## 请求示例

1. 执行 `hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_list": [
      {}
    ],
    "language": "value",
    "time_zone": "value",
    "user_defined_columns": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDBforopenGauss ExportInstanceInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    **参数解释**:
    csv格式字符串
    **取值范围**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"实例名称,实例备注,实例ID,实例类型,产品类型,数据库引擎版本,实例状态,计费模式,性能规格,可用区,内网地址,内网域名,IPv6地址,数据库端口,弹性公网IP,创建时间,存储空间类型,存储空间大小,虚拟私有云,虚拟私有云ID,安全组,企业项目,已升级热补丁版本,部署形态,目标版本 gauss-zlq-1,,e81eb780836340ea83007a004342171ein14,集中式版,企业版,GAUSSDBV2.0-9.0.0.SPC0500,正常,按需计费,4核|16GB,可用区1 |可用区3 |可用区2 ,192.168.0.217 / 192.168.0.139 / 192.168.0.91 / 192.168.0.204,,,8000,,\"2025/12/08 14:49:49 GMT+08:00\",超高IO,40GB,default_vpc,8293cb58-053d-4789-a6ab-485f6c191fc5,default,default,,1主2备"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
