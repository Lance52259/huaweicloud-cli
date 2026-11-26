# ListVulHandleTaskDetail

查询漏洞处置任务详情列表

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/handle/task/{{task_id}}/details`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    path    **参数解释**:
    漏洞处置任务ID
    **约束限制**:
    必填
    **取值范围**:
    字符长度1-36位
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
  --handle_status
    optional    string    query    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - ready：待执行。
    - running：执行中。
    - success：处置成功。
    - failed：处置失败。
    
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListVulHandleTaskDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHandleTaskDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListVulHandleTaskDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    记录总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_id
    string    **参数解释**:
    主机ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].public_ip
    string    **参数解释**:
    公网IP
    **取值范围**:
    字符长度0-128位
  data_list.[N].private_ip
    string    **参数解释**:
    私网IP
    **取值范围**:
    字符长度0-128位
  data_list.[N].asset_value
    string    **参数解释**:
    资产重要性
    **取值范围**:
    - important：重要。
    - common：一般。
    - test：测试。
  data_list.[N].vul_id
    string    **参数解释**:
    漏洞ID
    **取值范围**:
    字符长度1-512位
  data_list.[N].vul_name
    string    **参数解释**:
    漏洞名称
    **取值范围**:
    字符长度0-256位
  data_list.[N].handle_status
    string    **参数解释**:
    处置状态
    **取值范围**:
    - ready：待执行。
    - running：执行中。
    - success：处置成功。
    - failed：处置失败。
  data_list.[N].failed_reason
    string    **参数解释**:
    失败原因
    **取值范围**:
    字符长度0-512位
  data_list.[N].failed_reason_description
    string    **参数解释**:
    失败原因的业务语言描述
    **取值范围**:
    字符长度0-512位
  data_list.[N].failed_reason_solution
    string    **参数解释**:
    失败原因的解决方案
    **取值范围**:
    字符长度0-512位
  data_list.[N].app_name
    string    **参数解释**:
    存在漏洞的软件名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].app_version
    string    **参数解释**:
    存在漏洞的软件版本
    **取值范围**:
    字符长度0-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "openssl",
      "app_version": "1.1.1",
      "asset_value": "important",
      "failed_reason": "不涉及",
      "failed_reason_description": "处置成功",
      "failed_reason_solution": "不涉及",
      "handle_status": "success",
      "host_id": "eab583a8-ff16-4b7a-aefc-e95ad3a78388",
      "host_name": "host-001",
      "private_ip": "192.168.0.148",
      "public_ip": "100.85.217.247",
      "vul_id": "EulerOS-SA-2024-1351",
      "vul_name": "Linux漏洞"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
