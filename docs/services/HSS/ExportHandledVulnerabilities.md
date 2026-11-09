# ExportHandledVulnerabilities

创建历史处理的漏洞导出任务。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/vulnerability/history/export-task`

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
  --export_headers.[N].[N]
    required    array<string>    body    表头信息，列表包含两个元素：第一个元素为该列数据的key，第二个元素为该列的表头名称；合法的key值及其对应的表头（表头名称可自定义）：
      - enterprise_project_name：企业项目
      - vul_name：漏洞名称
      - vul_id：漏洞ID
      - label_info：漏洞标签
      - description：漏洞描述
      - host_name：服务器名称
      - host_id：服务器ID
      - app_info：受影响的软件信息
      - repair_priority：修复优先级
      - url：参考链接
      - solution_detail：修复建议
      - scan_time：最近扫描时间
      - repair_cmd：修复命令
      - intranet_ip：服务器IP
      - cve_info：漏洞的cve信息
      - status：漏洞状态
      - handle_user_name：处置人用户名
      - app_path：应用漏洞路径
  --asset_value
    optional    string    body    资产重要性
    important:重要
    common：一般
    test：测试
  --export_size
    optional    integer    body    导出数据条数
  --group_name
    optional    string    body    服务器组名称
  --handle_cycle
    optional    string    body    需要查询的漏洞处置周期：
      - today：查询今日处理的数据
      - all：查询所有已处理数据
  --host_ip
    optional    string    body    主机ip
  --host_name
    optional    string    body    主机名称
  --is_affect_business
    optional    boolean    body    是否影响业务
  --label
    optional    string    body    漏洞标签
  --repair_priority
    optional    string    body    漏洞修复优先级,包含如下
    - Critical 紧急
    - High 高
    - Medium 中
    - Low 低
  --specific_vuls.[N].host_id
    optional    string    body    主机id
  --specific_vuls.[N].vul_id
    optional    string    body    漏洞id
  --status
    optional    string    body    漏洞状态
      - vul_status_unfix : 未处理
      - vul_status_ignored : 已忽略
      - vul_status_verified : 验证中
      - vul_status_fixing : 修复中
      - vul_status_fixed : 修复成功
      - vul_status_reboot : 修复成功待重启
      - vul_status_failed : 修复失败
      - vul_status_fix_after_reboot : 请重启主机再次修复
  --type
    optional    string    body    漏洞类型，包含如下：
      -linux_vul : linux漏洞
      -windows_vul : windows漏洞
      -web_cms : Web-CMS漏洞
      -app_vul : 应用漏洞
      -urgent_vul : 应急漏洞
  --vul_name
    optional    string    body    漏洞名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ExportHandledVulnerabilities --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ExportHandledVulnerabilities --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "asset_value": "important",
    "export_headers": [
      {}
    ],
    "export_size": 0,
    "group_name": "group1",
    "handle_cycle": "all",
    "host_ip": "1.1.1.1",
    "host_name": "myhost",
    "is_affect_business": true,
    "label": "需要重启",
    "repair_priority": "Critical",
    "specific_vuls": [
      {
        "host_id": "29fbd337-xxxx-xxxx-97b9-xxxxxxxxxxxxx",
        "vul_id": "EulerOS-SA-2024-1351"
      }
    ],
    "status": "vul_status_ignored",
    "type": "linux_vul",
    "vul_name": "EulerOS-SA-2024-1351"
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
hcloud HSS ExportHandledVulnerabilities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    任务ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "task_id": "xxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
