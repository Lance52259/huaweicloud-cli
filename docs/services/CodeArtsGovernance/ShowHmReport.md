# ShowHmReport

获取鸿蒙生态应用检查结果

- 云服务：CodeArtsGovernance（CodeArtsGovernance）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secapp/oh-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    optional    string    query    任务ID
```

## 请求示例

```bash
hcloud CodeArtsGovernance ShowHmReport --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  data.report.[N].detail.vuln_info.[N].problem_file_path
    string    问题文件路径
  data.report.[N].detail.vuln_info.[N].identity_info
    string    问题特征信息
  data.report.[N].detail.vuln_info.[N].risk_level
    string    问题等级
  data.report.[N].detail.vuln_info.[N].app_name
    string    应用名称
  data.report.[N].detail.vuln_info.[N].category_id
    string    问题项大类id
  data.report.[N].detail.vuln_info.[N].type_cn
    string    问题项大类中文名
  data.report.[N].detail.vuln_info.[N].type_en
    string    问题项大类英文名
  data.report.[N].detail.vuln_info.[N].problem_cn
    string    问题描述中文
  data.report.[N].detail.vuln_info.[N].problem_en
    string    问题描述英文
  data.report.[N].detail.vuln_info.[N].solution_cn
    string    解决办法中文
  data.report.[N].detail.vuln_info.[N].solution_en
    string    解决办法英文
  data.report.[N].detail.vuln_info.[N].detection_scenario_cn
    string    问题详细描述中文
  data.report.[N].detail.vuln_info.[N].detection_scenario_en
    string    问题详细描述英文
  data.report.[N].detail.vuln_info.[N].wiki_url
    string    问题wiki
  data.report.[N].detail.vuln_info.[N].standard_info
    string    问题来源规范
  data.report.[N].detail.vuln_info.[N].confirm_state
    integer    漏洞确认: 0 - 未确认 1 - 已确认
  data.report.[N].detail.vuln_info.[N].confirm_result
    integer    漏洞确认结果: 0 - 未误报 1 - 误报
  data.report.[N].detail.vuln_info.[N].confirmer
    string    确认人
  data.report.[N].detail.vuln_info.[N].confirm_description
    string    确认描述
  data.report.[N].detail.vuln_info.[N].confirm_time
    string    确认时间
  data.report.[N].detail.vuln_info.[N].dts_id
    string    问题单编号
  data.report.[N].detail.vuln_info.[N].standard_no
    string    标准标号
  data.report.[N].file_name
    string    文件名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "0000",
  "data": {
    "report": [
      {
        "detail": {
          "vuln_info": [
            {
              "app_name": "moreAppCase.hap",
              "category_id": "f2839f6f-0732-11ed-9293-fa163e26e598",
              "confirm_description": "",
              "confirm_result": 0,
              "confirm_state": 0,
              "confirm_time": null,
              "confirmer": "",
              "detection_scenario_cn": "应禁止使用类型为backup的ExtensitionAbility，应用私有目录数据可以被无权限备份并篡改",
              "detection_scenario_en": "Backup data detection",
              "dts_id": "",
              "identity_info": "type : \"backup\"",
              "problem_cn": "备份属性检测",
              "problem_en": "Data Backup Detection",
              "problem_file_path": "module.json",
              "risk_level": "Major",
              "solution_cn": "除非有必要的情况，否则禁止使用类型为backup的ExtensionAbilities",
              "solution_en": "",
              "standard_info": "《鸿蒙应用生态治理应用测试标准》V4.0.0",
              "standard_no": "3.1.5.2",
              "type_cn": "备份属性检测",
              "type_en": "Data Backup Detection"
            },
            {
              "app_name": "moreAppCase.hap",
              "category_id": "d607ca46-0732-11ed-9293-fa163e26e598",
              "confirm_description": "",
              "confirm_result": 0,
              "confirm_state": 0,
              "confirm_time": null,
              "confirmer": "",
              "detection_scenario_cn": "动态公共事件接收器进行访问权限控制",
              "detection_scenario_en": "Dynamic public event receiver for access permission control",
              "dts_id": "",
              "identity_info": "createSubscriber()",
              "problem_cn": "动态公共事件接收器进行访问权限控制",
              "problem_en": "Dynamic public event receiver for access permission control",
              "problem_file_path": "com.example.testmoreappcase.entry.ets.entryability.EntryAbility.func_main_0",
              "risk_level": "Minor",
              "solution_cn": "需要对涉及敏感功能的公共事件接收器进行访问权限控制",
              "solution_en": "",
              "standard_info": "《鸿蒙应用生态治理应用测试标准》4.0.0",
              "standard_no": "3.1.1.4",
              "type_cn": "动态公共事件接收器进行访问权限控制",
              "type_en": "Dynamic public event receiver for access permission control"
            }
          ]
        },
        "file_name": "moreAppCase.hap"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
