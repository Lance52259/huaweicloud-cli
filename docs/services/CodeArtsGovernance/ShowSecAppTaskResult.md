# ShowSecAppTaskResult

获取移动应用安全任务结果

- 云服务：CodeArtsGovernance（CodeArtsGovernance）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/secapp/task-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    string    query    任务ID
```

## 请求示例

```bash
hcloud CodeArtsGovernance ShowSecAppTaskResult --cli-profile=profileName --project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  basic_info.app_name
    string    应用名称，移动应用特有
  basic_info.package_name
    string    文件包名
  basic_info.file_size
    integer    文件大小
  basic_info.version_code
    integer    版本号
  basic_info.min_sdk
    string    最小SDK版本
  basic_info.target_sdk
    string    目标SDK版本
  basic_info.sha1
    string    文件SHA1值
  basic_info.sha256
    string    文件SHA256值
  basic_info.md5
    string    文件MD5值
  basic_info.issuer
    string    证书发布者
  basic_info.owner
    string    证书拥有者
  basic_info.effective_date
    string    证书有效日期
  basic_info.algorithm
    string    算法
  basic_info.public_key
    string    证书公钥
  apk_component_info.permission.[N].perm_name
    string    权限名称
  apk_component_info.permission.[N].desc
    string    权限描述
  apk_component_info.permission.[N].pro_level_name
    string    权限保护级别
  apk_component_info.permission.[N].perm_type_name
    string    权限类型
  apk_component_info.activity.[N].name
    string    组件名称
  apk_component_info.activity.[N].action_list.[N]
    array<string>    动作列表
  apk_component_info.activity.[N].category_list.[N]
    array<string>    类别列表
  apk_component_info.activity.[N].is_main_activity
    boolean    主要活动
  apk_component_info.activity.[N].exported
    string    导出
  apk_component_info.service.[N].name
    string    组件名称
  apk_component_info.service.[N].action_list.[N]
    array<string>    动作列表
  apk_component_info.service.[N].category_list.[N]
    array<string>    类别列表
  apk_component_info.service.[N].is_main_activity
    boolean    主要活动
  apk_component_info.service.[N].exported
    string    导出
  apk_component_info.provider.[N].name
    string    组件名称
  apk_component_info.provider.[N].action_list.[N]
    array<string>    动作列表
  apk_component_info.provider.[N].category_list.[N]
    array<string>    类别列表
  apk_component_info.provider.[N].is_main_activity
    boolean    主要活动
  apk_component_info.provider.[N].exported
    string    导出
  apk_component_info.receive.[N].name
    string    组件名称
  apk_component_info.receive.[N].action_list.[N]
    array<string>    动作列表
  apk_component_info.receive.[N].category_list.[N]
    array<string>    类别列表
  apk_component_info.receive.[N].is_main_activity
    boolean    主要活动
  apk_component_info.receive.[N].exported
    string    导出
  hap_component_info.permission.[N].perm_name
    string    权限名称
  hap_component_info.permission.[N].desc
    string    权限描述
  hap_component_info.permission.[N].pro_level_name
    string    权限保护级别
  hap_component_info.permission.[N].perm_type_name
    string    权限类型
  hap_component_info.page.[N].name
    string    组件名称
  hap_component_info.page.[N].visible
    boolean    元能力可见
  hap_component_info.page.[N].actions_with_entities.[N].actions.[N]
    array<string>    动作列表
  hap_component_info.page.[N].actions_with_entities.[N].entities.[N]
    array<string>    实体列表
  hap_component_info.service.[N].name
    string    组件名称
  hap_component_info.service.[N].visible
    boolean    元能力可见
  hap_component_info.service.[N].actions_with_entities.[N].actions.[N]
    array<string>    动作列表
  hap_component_info.service.[N].actions_with_entities.[N].entities.[N]
    array<string>    实体列表
  hap_component_info.data.[N].name
    string    组件名称
  hap_component_info.data.[N].visible
    boolean    元能力可见
  hap_component_info.data.[N].actions_with_entities.[N].actions.[N]
    array<string>    动作列表
  hap_component_info.data.[N].actions_with_entities.[N].entities.[N]
    array<string>    实体列表
  vuln_list.[N].category
    string    漏洞类型
  vuln_list.[N].principle
    string    漏洞原理
  vuln_list.[N].solution
    string    解决方案
  vuln_list.[N].vuln_items.[N].desc
    string    漏洞项描述
  vuln_list.[N].vuln_items.[N].risk_level
    string    风险等级
  vuln_list.[N].vuln_items.[N].vuln_rules.[N].file_path
    string    问题文件
  vuln_list.[N].vuln_items.[N].vuln_rules.[N].identity_info
    string    特征信息
  privacy_compliance_list.[N].category
    string    隐私合规类型
  privacy_compliance_list.[N].subtype_list.[N].desc
    string    隐私合规子类型描述
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].checker_rule
    string    检测项
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].checker_entry
    string    规范检测项条目
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].checker_result
    string    规则检测项结果
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].checker_stack
    string    调用栈信息
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].privacy_policy_evidences
    string    隐私声明
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].pass
    boolean    是否通过
  privacy_compliance_list.[N].subtype_list.[N].checker_rules.[N].rectify_suggestion
    string    修复建议
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apk_component_info": {
    "activity": [
      {
        "action_list": [
          "android.intent.action.MAIN"
        ],
        "category_list": [
          "android.intent.category.LAUNCHER"
        ],
        "exported": "EXPORTED_FALSE",
        "is_main_activity": false,
        "name": "com.example.bughunter.MainActivity"
      }
    ],
    "permission": [
      {
        "desc": "允许应用写入 SD 卡",
        "perm_name": "android.permission.WRITE_EXTERNAL_STORAGE",
        "perm_type_name": "系统权限",
        "pro_level_name": "dangerous"
      }
    ],
    "provider": [
      {
        "action_list": null,
        "category_list": null,
        "exported": "EXPORTED_TRUE",
        "is_main_activity": false,
        "name": "com.example.bughunter.ComponentSecurity.ExportProvider"
      }
    ],
    "receive": [
      {
        "action_list": [
          "android.provider.Telephony.SECRET_CODE"
        ],
        "category_list": null,
        "exported": "EXPORTED_FALSE",
        "is_main_activity": false,
        "name": "com.example.bughunter.ManifestSecurity.SecretCodeReceiver"
      }
    ],
    "service": [
      {
        "action_list": null,
        "category_list": null,
        "exported": "EXPORTED_TRUE",
        "is_main_activity": false,
        "name": "com.example.bughunter.ComponentSecurity.ExportService"
      }
    ]
  },
  "basic_info": {
    "algorithm": "SHA1withRSA",
    "app_name": "xxx.apk或xxx.hap",
    "effective_date": "2013-11-18 19:25:05 - 2113-10-25 19:25:57",
    "file_size": 1590083,
    "issuer": "C=US, O=Android, CN=Android Debug",
    "md5": "5733CF242C79D724E223******",
    "min_sdk": "10",
    "owner": "C=US, O=Android, CN=Android Debug",
    "package_name": "com.package.xxx",
    "public_key": "EC, key length: 384 bits",
    "sha1": "04BD8D593A13A00485F******",
    "sha256": "2a51c0b0efbf121d55976f1f0278cf4615******",
    "target_sdk": "19",
    "version_code": 15
  },
  "hap_component_info": {
    "data": [
      {
        "actions_with_entities": [
          {
            "actions": null,
            "entities": [
              "entity.system.data"
            ]
          }
        ],
        "name": "com.huawei.hmpermissiontest.Data",
        "visible": false
      }
    ],
    "page": [
      {
        "actions_with_entities": [
          {
            "actions": [
              "action.system.page"
            ],
            "entities": [
              "entity.system.page"
            ]
          }
        ],
        "name": "com.huawei.hmpermissiontest.Page",
        "visible": false
      }
    ],
    "permission": [
      {
        "desc": "允许应用与 Wi-Fi 接入点建立和断开连接，并更改 Wi-Fi网络的设备配置",
        "perm_name": "android.permission.CHANGE_WIFI_STATE",
        "perm_type_name": "系统权限",
        "pro_level_name": "dangerous"
      }
    ],
    "service": [
      {
        "actions_with_entities": [
          {
            "actions": [
              "action.system.service"
            ],
            "entities": null
          }
        ],
        "name": "com.huawei.hmpermissiontest.Service",
        "visible": false
      }
    ]
  },
  "privacy_compliance_list": [
    {
      "category": "违规使用用户个人信息",
      "subtype_list": [
        {
          "checker_rules": [
            {
              "checker_entry": "未经用户同意，不应以特定频率收集个人信息",
              "checker_result": "应用使用时，高频读取用户数据基站定位信息，但相应行为没有在隐私策略声明中说明。",
              "checker_rule": "应用高频收集用户数据但未明示",
              "checker_stack": "java.lang.Thread.run(Thread.java:929)",
              "pass": false,
              "privacy_policy_evidences": "本机电话号码......",
              "rectify_suggestion": "建议......"
            }
          ],
          "desc": "APP未经用户同意或超范围使用用户个人信息"
        }
      ]
    }
  ],
  "vuln_list": [
    {
      "category": "Cipher安全检测非对称密码算法检测",
      "principle": "使用不安全的加密方式会造成无法满足加密保护需求，攻击者可通过特定方式获取被加密的明文。",
      "solution": "使用安全的加密方法，不要使用已经过时的或被认为不安全的加密方法。",
      "vuln_items": [
        {
          "desc": "程序中使用了弱加密算法，存在被破译的风险。",
          "risk_level": "高危",
          "vuln_rules": [
            {
              "file_path": "com/xxx/camerasdk/a/f.java",
              "identity_info": "f.a(byte[], String) : byte[]"
            }
          ]
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
