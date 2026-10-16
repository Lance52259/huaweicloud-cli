# ListWebTamperImageOptions

查询容器网页版防篡改镜像选项列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/image-options`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**:
    查询镜像类型
    **约束限制**:
    不涉及。
    **取值范围**:
    - registry：仓库镜像。
    - local：本地镜像。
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
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-512位
    **默认取值**:
    不涉及
  --image_namespace
    optional    string    query    **参数解释**:
    仓库镜像的组织名称
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-512位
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
  --registry_name
    optional    string    query    **参数解释**:
    仓库镜像镜像仓名称
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-512位
    **默认取值**:
    不涉及
  --registry_type
    optional    string    query    **参数解释**:
    仓库镜像镜像仓类型
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-512位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWebTamperImageOptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebTamperImageOptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_name": "value",
    "image_namespace": "value",
    "image_type": "value",
    "limit": 1,
    "offset": 1,
    "registry_name": "value",
    "registry_type": "value"
  }
}
```

```bash
hcloud HSS ListWebTamperImageOptions --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-512位
  data_list.[N].image_full_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-512位
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-64位
  data_list.[N].image_version_list.[N]
    array<string>    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  data_list.[N].image_namespace
    string    **参数解释**:
    仓库镜像的组织名称
    **取值范围**:
    字符长度0-512位
  data_list.[N].registry_name
    string    **参数解释**:
    镜像仓库名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].registry_type
    string    **参数解释**：
    镜像仓库类型
    **取值范围**：
    - SwrPrivate：swr私有。
    - SwrShared：swr共享。
    - SwrEnterprise：swr企业。
    - Harbor：harbor仓库。
    - Jfrog：jfrog仓库。
    - Other：其他仓库。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "image_full_name": "test/test_namespace/test_image",
      "image_id": "xxx-xxx-xxx",
      "image_name": "test_image",
      "image_namespace": "test_namespace",
      "image_version_list": [
        "v1"
      ],
      "registry_name": "test",
      "registry_type": "SwrPrivate"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
