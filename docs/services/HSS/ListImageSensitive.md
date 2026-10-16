# ListImageSensitive

查询镜像的敏感信息，若镜像类型为cicd镜像，则需传参镜像类型和镜像id唯一确定一条cicd镜像信息；若镜像类型为其他镜像仓类型，需要传参镜像类型、组织名称、镜像名称、镜像版本名称唯一确定一条其他镜像信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{image_id}}/sensitive`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    **参数解释**:
    区域ID，用于查询目的区域内的资产。获取方式请参见[获取区域ID](hss_02_0026.xml)。
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_id
    required    string    path    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：SWR私有镜像。
    - shared_image：SWR共享镜像。
    - instance_image：SWR企业版镜像。
    - cicd : cicd镜像。
    - harbor ：Harbor仓库镜像。
    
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
  --file_path
    optional    string    query    **参数解释**:
    文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --handle_status
    optional    string    query    **参数解释**:
    是否已处理
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理。
    - handled：已处理。
    
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --image_version
    optional    string    query    **参数解释**:
    镜像版本名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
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
  --namespace
    optional    string    query    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --severity
    optional    string    query    **参数解释**:
    威胁等级
    **约束限制**:
    不涉及
    **取值范围**:
    - critical：致命。
    - high：高危。
    - medium：中危。
    - low : 低危。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageSensitive --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageSensitive --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "image_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "file_path": "value",
    "handle_status": "value",
    "image_name": "value",
    "image_type": "value",
    "image_version": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "severity": "value"
  }
}
```

```bash
hcloud HSS ListImageSensitive --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483547
  data_list.[N].sensitive_info_id
    string    **参数解释**:
    敏感事件编号
    **取值范围**:
    字符长度0-128位
  data_list.[N].severity
    string    **参数解释**:
    威胁等级
    **取值范围**:
    - critical：致命。
    - high：高危。
    - medium：中危。
    - low : 低危。
  data_list.[N].name
    string    **参数解释**:
    规则名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].description
    string    **参数解释**:
    规则描述
    **取值范围**:
    字符长度0-128位
  data_list.[N].position
    string    **参数解释**:
    漏洞所在镜像层
    **取值范围**:
    字符长度0-128位
  data_list.[N].file_path
    string    **参数解释**:
    文件路径
    **取值范围**:
    字符长度0-128位
  data_list.[N].content
    string    **参数解释**:
    敏感信息内容
    **取值范围**:
    字符长度0-128位
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最后一次检测时间，时间单位 毫秒（ms）
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].handle_status
    string    **参数解释**:
    是否已处理
    **取值范围**:
    - unhandled：未处理。
    - handled：已处理。
  data_list.[N].operate_accept
    string    **参数解释**:
    操作类型
    **取值范围**:
    - ignore ：忽略。
    - do_not_ignore ：取消忽略。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "content": "--****--",
      "description": "PKCS8私钥",
      "file_path": "/home/sensitivecontent.txt",
      "handle_status": "unhandled",
      "latest_scan_time": 1716534069830,
      "name": "PKCS8私钥",
      "operate_accept": "ignore",
      "position": "sha256:2c07d7001e7b2afbe4a270883dfd2c7281f8cfdbe7a43592bae662badd39dfd2",
      "sensitive_info_id": "ee02b282-1cf4-4a6a-ac7f-78b42164bb99",
      "severity": "high"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
