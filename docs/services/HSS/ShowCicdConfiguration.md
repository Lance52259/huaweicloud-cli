# ShowCicdConfiguration

查询CI/CD配置信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/cicd/configurations/{{cicd_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cicd_id
    required    string    path    **参数解释**
    CI/CD标识
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    
    **默认取值**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
```

## 请求示例

```bash
hcloud HSS ShowCicdConfiguration --cli-profile=profileName --project_id=value --cicd_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  cicd_id
    string    **参数解释**
    CI/CD标识
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    
    **默认取值**
    不涉及
  cicd_name
    string    **参数解释**
    CI/CD名称
    **约束限制**
    不涉及
    **取值范围**
    字符长度0-128位
    
    **默认取值**
    不涉及
  associated_images_num
    integer    **参数解释**
    关联镜像扫描数量
    **约束限制**
    不涉及
    **取值范围**
    最小值0，最大值2147483647
    
    **默认取值**
    不涉及
  vulnerability_whitelist.[N]
    array<string>    **参数解释**
    漏洞白名单
    **约束限制**
    不涉及
    **取值范围**
    白名单数量范围0-1000
    
    **默认取值**
    不涉及
  vulnerability_blocklist.[N]
    array<string>    **参数解释**
    漏洞黑名单
    **约束限制**
    不涉及
    **取值范围**
    黑名单数量范围0-1000
    
    **默认取值**
    不涉及
  image_whitelist.[N]
    array<string>    **参数解释**
    镜像白名单
    **约束限制**
    不涉及
    **取值范围**
    白名单数量范围0-1000
    
    **默认取值**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associated_images_num": 5,
  "cicd_id": "XXX",
  "cicd_name": "test",
  "image_whitelist": [
    "swr.cn-north-4.myhuaweicloud.com/hwofficial/base-node-problem-detector:latest"
  ],
  "vulnerability_blocklist": [
    "DSA-4633-1"
  ],
  "vulnerability_whitelist": [
    "DSA-4633-1"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
