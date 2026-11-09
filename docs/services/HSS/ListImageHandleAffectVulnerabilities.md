# ListImageHandleAffectVulnerabilities

查询镜像漏洞处置操作影响的漏洞列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/vulnerability/handle-affect-vulnerabilities`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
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
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512
    **默认取值**:
    不涉及
  --vul_name
    optional    string    query    **参数解释**:
    漏洞名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512
    **默认取值**:
    不涉及
  --image_type
    required    string    body    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像
    - registry：仓库镜像
    - cicd：cicd镜像
    
    **默认取值**:
    不涉及
  --operate_type
    required    string    body    **参数解释**:
    对漏洞做的处置动作
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - not_ignore：取消忽略
    - manual_repair：人工修复
    - add_to_whitelist：加白
    
    **默认取值**:
    不涉及
  --select_type
    required    string    body    **参数解释**:
    处置漏洞范围的类型
    **约束限制**:
    不涉及
    **取值范围**:
    - all_vul：处置所有漏洞
    - specific_image_all_vul：处置指定镜像的所有漏洞
    - specific_vul_all_image：处置指定漏洞的全部镜像
    - vul_view：通过漏洞维度指定需要处置的漏洞和镜像信息
    - image_view：通过镜像维度指定需要处置的漏洞和镜像信息
    
    **默认取值**:
    不涉及
  --type
    required    string    body    **参数解释**:
    漏洞类型
    **约束限制**:
    不涉及
    **取值范围**:
    - linux_vul：Linux系统漏洞
    - app_vul：应用漏洞
    
    **默认取值**:
    不涉及
  --handle_status
    optional    string    body    **参数解释**:
    需要处置的漏洞状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：待处理的漏洞
    - handled：已处理的漏洞
    
    **默认取值**:
    不涉及
  --image_data_list.[N].image_id
    optional    string    body    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --image_data_list.[N].vul_id_list.[N]
    optional    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_id_list.[N]
    optional    array<string>    body    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --remark
    optional    string    body    **参数解释**:
    处置操作的描述信息
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --vul_data_list.[N].image_id_list.[N]
    optional    array<string>    body    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --vul_data_list.[N].vul_id
    optional    string    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --vul_id_list.[N]
    optional    array<string>    body    **参数解释**:
    漏洞id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListImageHandleAffectVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageHandleAffectVulnerabilities --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "handle_status": "unhandled",
    "image_data_list": [
      {
        "image_id": "ff8xxxx4-376c-xxxx-adxx-15ae3xxxx18c",
        "vul_id_list": [
          {}
        ]
      }
    ],
    "image_id_list": [
      {}
    ],
    "image_type": "local",
    "operate_type": "ignore",
    "remark": "some tips.",
    "select_type": "image_view",
    "type": "linux_vul",
    "vul_data_list": [
      {
        "image_id_list": [
          {}
        ],
        "vul_id": "DSA-5139-1"
      }
    ],
    "vul_id_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_name": "value",
    "limit": 1,
    "offset": 1,
    "vul_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListImageHandleAffectVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_vul_num
    integer    **参数解释**:
    镜像-漏洞总条数
    **取值范围**:
    最小值0，最大值2147483547
  vul_num
    integer    **参数解释**:
    漏洞个数
    **取值范围**:
    最小值0，最大值2147483547
  image_num
    integer    **参数解释**:
    镜像个数
    **取值范围**:
    最小值0，最大值2147483547
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-512
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-512
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞id
    **取值范围**:
    字符长度0-512
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-512
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "image_id": "b1ae2e05-e367-4c03-acb7-b3911fd4441b",
      "image_name": "mysql/mysql-server",
      "vul_id": "HCVD-APP-CVE-2023-22005",
      "vul_name": "CVE-2023-22005"
    },
    {
      "image_id": "b1ae2e05-e367-4c03-acb7-b3911fd4441b",
      "image_name": "mysql/mysql-server",
      "vul_id": "HCVD-APP-CVE-2023-22008",
      "vul_name": "CVE-2023-22008"
    }
  ],
  "image_num": 1,
  "total_vul_num": 2,
  "vul_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
