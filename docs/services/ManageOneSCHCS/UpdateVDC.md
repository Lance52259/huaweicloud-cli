# UpdateVDC

修改VDC，只支持修改VDC名称及描述字段。
接口已废弃，建议使用PUT /rest/vdc/v3.1/vdcs/{vdc_id}替代。

curl调用示例:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://{endpoint}/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA项|定义|
|-----|-----|
|请求成功率| >=99.9%|
|可用性|Tier1|
|数据一致性|最终一致，不一致时长<1分钟|
|吞吐量|60次/分钟|
|吞吐量|10次/秒|
|TP50请求时延|1500ms|
|TP99.9请求时延|3000ms|


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`PUT /rest/vdc/v3.0/vdcs/{{vdc_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --vdc_id
    required    string    path    VDC id，只能包含小写字母、数字、中划线，长度在1-36之间。
  --vdc.name
    required    string    body    VDC名称，长度为1-64位，只能由中文、英文字母(不区分大小写)、数字、下划线组成，且不能以数字、"op_"、"shadow_"开头。
  --vdc.description
    optional    string    body    描述，长度在0-255之间，不能包含"<"和">"。
  --vdc.extra
    optional    string    body    扩展信息,长度为0-1024位。
  --vdc.is_domain
    optional    boolean    body    是否同步修改租户信息。
  --vdc.mfa_status
    optional    boolean    body    是否修改双因子认证开关，true开启，false不开启。
  --vdc.processes.process_id
    optional    string    body    审批流程ID，长度为1-36个字符。
  --vdc.processes.status
    optional    string    body    关联操作，只能是add，modify，delete。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ManageOneSCHCS UpdateVDC --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS UpdateVDC --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "vdc": {
      "description": "value",
      "extra": "value",
      "is_domain": true,
      "mfa_status": true,
      "name": "value",
      "processes": {
        "process_id": "value",
        "status": "value"
      }
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ManageOneSCHCS UpdateVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "vdc": {
    "description": "",
    "domain_id": "385782ab956f4c4bac6c337c9cf1dff2",
    "id": "91ba27bc-6375-46a5-85b7-f836a7fc6be2",
    "level": 1,
    "name": "a0000dkvdc",
    "upper_vdc_id": "0"
  }
}
```

## 常见错误码

该云服务暂无内置错误码数据。
