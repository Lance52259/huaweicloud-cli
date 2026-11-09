# AddBaselineWhiteList

新增基线白名单。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/baseline/whitelist`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS AddBaselineWhiteList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS AddBaselineWhiteList --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "这是一个基线白名单备注",
    "host_id_list": [
      {}
    ],
    "os_type": "Linux",
    "rule_list": [
      {
        "check_type": "HCE1.1",
        "index_version": "4.1",
        "standard": "cn_standard"
      }
    ],
    "rule_type": "all_host"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS AddBaselineWhiteList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
