# ListCheckRuleResources

查询配置检查项影响到的资源列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/baseline/check-rule/resources`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --check_name
    required    string    query    **参数解释**:
    配置检查（基线）的名称，例如SSH、CentOS 7、Windows
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --check_rule_id
    required    string    query    **参数解释**:
    检查项ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cicd：cicd镜像
    - registry：仓库镜像
    
    **默认取值**:
    不涉及
  --standard
    required    string    query    **参数解释**:
    标准类型
    **约束限制**:
    不涉及
    **取值范围**:
    - cn_standard：等保合规标准
    - hw_standard：云安全实践标准
    **默认取值**:
    不涉及
  --type
    required    string    query    **参数解释**:
    类型
    **约束限制**:
    不涉及
    **取值范围**:
    - image : 镜像
    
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
  --scan_result
    optional    string    query    **参数解释**:
    检测结果
    **约束限制**:
    不涉及
    **取值范围**:
    - pass：通过
    - failed：未通过
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListCheckRuleResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCheckRuleResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "check_name": "value",
    "check_rule_id": "value",
    "enterprise_project_id": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "scan_result": "value",
    "standard": "value",
    "type": "value"
  }
}
```

```bash
hcloud HSS ListCheckRuleResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    受配置检测影响的镜像数据总量
  data_list.[N].namespace
    string    **参数解释**:
    组织名称
    **取值范围**:
    字符长度0-64
  data_list.[N].image_digest
    string    **参数解释**:
    镜像digest
    **取值范围**:
    字符长度0-128
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-128
  data_list.[N].image_version
    string    **参数解释**:
    镜像版本
    **取值范围**:
    字符长度0-128
  data_list.[N].image_type
    string    **参数解释**:
    镜像类型
    **取值范围**:
    - private_image：私有镜像
    - shared_image：共享镜像
    - instance_image：企业镜像
    - harbor：Harbor镜像
    - jfrog：Jfrog镜像
    - cicd：cicd镜像
  data_list.[N].registry_name
    string    **参数解释**:
    镜像仓库名称
    **取值范围**:
    字符长度0-128
  data_list.[N].image_size
    integer    **参数解释**:
    版本大小
    **取值范围**:
    大小0-2147483547
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "image_digest": "xxx",
      "image_name": "xxx",
      "image_size": 111,
      "image_type": "private_image",
      "image_version": "xxx",
      "namespace": "xxx",
      "registry_name": "xxx"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
