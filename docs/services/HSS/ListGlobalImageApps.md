# ListGlobalImageApps

获取镜像软件信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/apps`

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
  --app_name
    optional    string    query    **参数解释**:
    软件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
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
  --image_type
    optional    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - local：本地镜像。
    - registry：仓库镜像。
    - cicd : cicd镜像。
    
    **默认取值**:
    不涉及
  --is_compliant
    optional    boolean    query    **参数解释**:
    是否合规，只支持false
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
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

1. 执行 `hcloud HSS ListGlobalImageApps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListGlobalImageApps --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "image_type": "value",
    "is_compliant": true,
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListGlobalImageApps --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].app_name
    string    **参数解释**:
    软件名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].app_type
    string    **参数解释**:
    软件类型
    **取值范围**:
    字符长度0-128位
  data_list.[N].app_version
    string    **参数解释**:
    软件版本
    **取值范围**:
    字符长度0-128位
  data_list.[N].vul_num
    integer    **参数解释**:
    漏洞总数
    **取值范围**:
    最小值0，最大值20000
  data_list.[N].app_path
    string    **参数解释**:
    软件路径
    **取值范围**:
    字符长度0-128位
  data_list.[N].layer_digest
    string    **参数解释**:
    层digest
    **取值范围**:
    字符长度0-128位
  data_list.[N].is_compliant
    boolean    **参数解释**:
    是否合规，false为不合规
    **取值范围**:
    - true：是。
    - false：否。
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最后一次检测时间，时间单位 毫秒（ms）
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].image_type
    string    **参数解释**:
    仓库镜像类型，包含如下:
    **取值范围**:
    - SwrPrivate : swr私有镜像。
    - SwrShared : swr共享。
    - SwrEnterprise : swr企业。
    - Harbor : harbor仓库。
    - Jfrog : jfrog仓库。
    - Other : 其他仓库。
  data_list.[N].namespace
    string    **参数解释**:
    组织名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].image_version
    string    **参数解释**:
    镜像版本名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "acl",
      "app_path": "/usr",
      "app_type": "RPM",
      "app_version": "2.2.53-7.h1.eulerosv2r9.x86_64",
      "layer_digest": "sha256:bbfa5775dc0658fde7d5e85d6cb7646f106fa04de36e142653f237eefd120b4f",
      "vul_num": 0
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
