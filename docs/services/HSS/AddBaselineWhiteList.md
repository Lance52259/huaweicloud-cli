# AddBaselineWhiteList

新增基线白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/whitelist`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --os_type
    required    string    body    基线检查的操作系统
    - Linux
    - Windows
  --rule_type
    required    string    body    基线检查白名单的规则范围
    - specific_host：部分主机
    - all_host：全部主机
  --description
    optional    string    body    基线白名单备注
  --host_id_list.[N]
    optional    array<string>    body    rule_type为specific_host时，该字段为待添加的白名单主机id列表，rule_type为all_host时无该字段
  --rule_list.[N].check_type
    optional    string    body    基线检查的基线名称
  --rule_list.[N].index_version
    optional    string    body    基线检查的检查项标识
  --rule_list.[N].standard
    optional    string    body    标准类型，包含如下:
      - cn_standard : 等保合规标准
      - hw_standard : 云安全实践标准
      - cis_standard : 通用安全标准
```

## 请求示例

1. 执行 `hcloud HSS AddBaselineWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddBaselineWhiteList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "host_id_list": [
      {}
    ],
    "os_type": "value",
    "rule_list": [
      {
        "check_type": "value",
        "index_version": "value",
        "standard": "value"
      }
    ],
    "rule_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS AddBaselineWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
