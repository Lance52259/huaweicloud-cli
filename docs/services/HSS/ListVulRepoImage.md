# ListVulRepoImage

查询单个漏洞影响的镜像仓库中的镜像信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{vul_id}}/images`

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
  --vul_id
    required    string    path    **参数解释**:
    漏洞ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
    **默认取值**:
    不涉及
  --app_name
    optional    string    query    **参数解释**:
    软件名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-65535位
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
    镜像名称（支持模糊匹配）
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
```

## 请求示例

1. 执行 `hcloud HSS ListVulRepoImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulRepoImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "vul_id": "value"
  },
  "query": {
    "app_name": "value",
    "enterprise_project_id": "value",
    "image_id": "value",
    "image_name": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListVulRepoImage --cli-profile=profileName --cli-jsonInput=request.json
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
  data_list.[N].namespace
    string    **参数解释**:
    组织名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].image_id
    string    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-65535位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].app_name
    string    **参数解释**:
    应用名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].version
    string    **参数解释**:
    版本信息
    **取值范围**:
    字符长度0-65535位
  data_list.[N].tag_count
    integer    **参数解释**:
    镜像版本数
    **取值范围**:
    最小值0，最大值65535
  data_list.[N].image_type
    string    **参数解释**:
    镜像类型
    **取值范围**:
    - private_image：私有镜像仓库。
    - shared_image：共享镜像仓库。
  data_list.[N].data_list.[N].tag_id
    string    **参数解释**:
    版本id
    **取值范围**:
    字符长度0-65535位
  data_list.[N].data_list.[N].tag_name
    string    **参数解释**:
    版本名称
    **取值范围**:
    字符长度0-65535位
  data_list.[N].data_list.[N].size
    integer    **参数解释**:
    版本大小
    **取值范围**:
    最小值0，最大值2147483547
  data_list.[N].data_list.[N].app_name
    string    **参数解释**:
    版本app名称
    **取值范围**:
    字符长度0-65535位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "binutils",
      "data_list": [
        {
          "app_name": "binutils",
          "size": 2547,
          "tag_id": "1234567",
          "tag_name": "v1.0"
        }
      ],
      "image_id": "12345434445",
      "image_name": "performance_test",
      "image_type": "private_image",
      "namespace": "aaa",
      "tag_count": 1,
      "version": "v1.0"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
