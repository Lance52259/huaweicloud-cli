# ListLifecycleInfoLifecycleTemplate

查询运行态模型绑定的生命周期模板

- 云服务：IDT（IDT）
- 接口版本：v1
- 请求方式：`POST /rdm_{{appName}}_app/services/rdm/basic/api/LifecycleTemplate/queryLifecycleInfo`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenantId
    optional    string    header    Tenant Id
  --appName
    required    string    path    appName
  --applicationId
    optional    string    body    应用ID
  --params.decrypt
    optional    boolean    body    加密
  --params.id
    optional    integer    body    ID
```

## 请求示例

1. 执行 `hcloud IDT ListLifecycleInfoLifecycleTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IDT ListLifecycleInfoLifecycleTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "applicationId": "value",
    "params": {
      "decrypt": true,
      "id": 1
    }
  },
  "path": {
    "appName": "value"
  }
}
```

```bash
hcloud IDT ListLifecycleInfoLifecycleTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  curLifecycleTemplateAttached.[N].attachTemplateId
    integer    出厂默认生命周期模板Id
  curLifecycleTemplateAttached.[N].attachTemplateName
    string    出厂默认生命周期模板名称
  curLifecycleTemplateAttached.[N].attachTemplateNameEn
    string    出厂默认生命周期模板英文名称
  curLifecycleTemplateAttached.[N].flag
    integer    标志：1=找不到,2=已失效
  curLifecycleTemplateAttached.[N].id
    string    绑定的模板id
  curLifecycleTemplateAttached.[N].readOnly
    boolean    只读
  curLifecycleTemplateAttached.[N].stateAttrDescription
    string    状态描述
  curLifecycleTemplateAttached.[N].stateAttrDescriptionEn
    string    状态英文描述
  curLifecycleTemplateAttached.[N].stateAttrName
    string    状态名称
  curLifecycleTemplateAttached.[N].stateAttrNameEn
    string    状态英文名称
  curLifecycleTemplateAttached.[N].templateAttrDescription
    string    模板中文描述
  curLifecycleTemplateAttached.[N].templateAttrDescriptionEn
    string    模板英文描述
  curLifecycleTemplateAttached.[N].templateAttrName
    string    模板名称
  curLifecycleTemplateAttached.[N].templateAttrNameEn
    string    模板英文名称
  id
    integer    ID
  lifecycleTemplateAttached.[N].attachTemplateId
    integer    出厂默认生命周期模板Id
  lifecycleTemplateAttached.[N].attachTemplateName
    string    出厂默认生命周期模板名称
  lifecycleTemplateAttached.[N].attachTemplateNameEn
    string    出厂默认生命周期模板英文名称
  lifecycleTemplateAttached.[N].flag
    integer    标志：1=找不到,2=已失效
  lifecycleTemplateAttached.[N].id
    string    绑定的模板id
  lifecycleTemplateAttached.[N].readOnly
    boolean    只读
  lifecycleTemplateAttached.[N].stateAttrDescription
    string    状态描述
  lifecycleTemplateAttached.[N].stateAttrDescriptionEn
    string    状态英文描述
  lifecycleTemplateAttached.[N].stateAttrName
    string    状态名称
  lifecycleTemplateAttached.[N].stateAttrNameEn
    string    状态英文名称
  lifecycleTemplateAttached.[N].templateAttrDescription
    string    模板中文描述
  lifecycleTemplateAttached.[N].templateAttrDescriptionEn
    string    模板英文描述
  lifecycleTemplateAttached.[N].templateAttrName
    string    模板名称
  lifecycleTemplateAttached.[N].templateAttrNameEn
    string    模板英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "curLifecycleTemplateAttached": [
    {
      "attachTemplateId": 0,
      "attachTemplateName": "string",
      "attachTemplateNameEn": "string",
      "flag": 0,
      "id": "string",
      "readOnly": true,
      "stateAttrDescription": "string",
      "stateAttrDescriptionEn": "string",
      "stateAttrName": "string",
      "stateAttrNameEn": "string",
      "templateAttrDescription": "string",
      "templateAttrDescriptionEn": "string",
      "templateAttrName": "string",
      "templateAttrNameEn": "string"
    }
  ],
  "id": 0,
  "lifecycleTemplateAttached": [
    {
      "attachTemplateId": 0,
      "attachTemplateName": "string",
      "attachTemplateNameEn": "string",
      "flag": 0,
      "id": "string",
      "readOnly": true,
      "stateAttrDescription": "string",
      "stateAttrDescriptionEn": "string",
      "stateAttrName": "string",
      "stateAttrNameEn": "string",
      "templateAttrDescription": "string",
      "templateAttrDescriptionEn": "string",
      "templateAttrName": "string",
      "templateAttrNameEn": "string"
    }
  ]
}
```
### 成功响应示例（HTTP 201）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
