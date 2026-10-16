# ShowBaselineWhiteList

查询单个基线白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    query    基线白名单id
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
hcloud HSS ShowBaselineWhiteList --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  rule_type
    string    基线检查白名单的规则范围
    - specific_host：部分主机
    - all_host：全部主机
  os_type
    string    基线检查的操作系统
    - Linux
    - Windows
  index_version
    string    基线检查的检查项标识
  check_type
    string    基线检查的基线名称
  standard
    string    标准类型，包含如下:
      - cn_standard : 等保合规标准
      - hw_standard : 云安全实践标准
      - cis_standard : 通用安全标准
  tag
    string    基线检查中检查项的检查类型
    - 访问控制
    - 服务配置
  check_rule_name
    string    基线检查中检查项的名称
  host_id_list.[N]
    array<string>    白名单主机id列表
  description
    string    基线白名单备注
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_rule_name": "test",
  "check_type": "HCE1.1",
  "description": "基线白名单A",
  "host_id_list": [
    "00bd5209-d8df-43af-bf91-5c0cfc965a1a",
    "00bd5209-d8df-43af-bf91-5c0cfc965a1b",
    "00bd5209-d8df-43af-bf91-5c0cfc965a1c"
  ],
  "index_version": "4.1",
  "os_type": "Linux",
  "rule_type": "specific_host",
  "standard": "cn_standard",
  "tag": "访问控制"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
