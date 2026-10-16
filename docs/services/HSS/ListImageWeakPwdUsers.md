# ListImageWeakPwdUsers

查询镜像弱口令检测结果列表，若镜像类型为cicd镜像，则需传参镜像类型和镜像id唯一确定一条cicd镜像信息；若镜像类型为其他镜像仓类型，需要传参镜像类型、组织名称、镜像名称、镜像版本名称唯一确定一条其他镜像信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/baseline/weak-password-users`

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
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：私有镜像仓库。
    - shared_image：共享镜像仓库。
    - instance_image：企业镜像。
    - registry : 仓库镜像。
    - cicd ：cicd镜像。
    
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
  --image_id
    optional    string    query    **参数解释**:
    镜像id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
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
  --instance_id
    optional    string    query    **参数解释**:
    企业仓库实例ID，swr共享版无需使用该参数
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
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
  --tag_name
    optional    string    query    **参数解释**:
    镜像版本名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --user_name
    optional    string    query    **参数解释**:
    弱口令账号名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageWeakPwdUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageWeakPwdUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "image_type": "value",
    "instance_id": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "tag_name": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud HSS ListImageWeakPwdUsers --cli-profile=profileName --cli-jsonInput=request.json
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
    最小值0，最大值2147483647
  data_list.[N].namespace
    string    **参数解释**:
    组织名称（只有私有镜像和共享镜像有该字段，本地镜像没有）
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
    字符长度0-128位
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-128位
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
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最后一次检测时间，时间单位 毫秒（ms）
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].user_name
    string    **参数解释**:
    弱口令账号名称
    **取值范围**:
    字符长度0-32位
  data_list.[N].service_type
    string    **参数解释**:
    账号类型
    **取值范围**:
    - system : 系统。
  data_list.[N].duration
    integer    **参数解释**:
    弱口令使用时长，单位天
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].desensitized_weak_passwords
    string    **参数解释**:
    脱敏弱口令
    **取值范围**:
    字符长度0-128位
  data_list.[N].suggestion
    string    **参数解释**:
    修改建议
    **取值范围**:
    字符长度0-65534位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "duration": 375,
      "image_name": "webshell-ljx",
      "image_type": "SwrPrivate",
      "image_version": "v1",
      "namespace": "glz",
      "service_type": "system",
      "user_name": "test04"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
