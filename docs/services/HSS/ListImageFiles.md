# ListImageFiles

查询镜像文件列表，若镜像为cicd镜像，只需传参image_id,无需关注组织名称，镜像名称和镜像版本名称；若镜像类型为其他镜像类型，组织名称，镜像名称和镜像版本名称必填。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/{{image_id}}/files`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_id
    required    string    path    **参数解释**:
    镜像id
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **取值范围**:
    - private_image : 私有镜像仓库
    - shared_image : 共享镜像仓库
    - instance_image : 企业镜像
    - cicd : cicd镜像
    - harbor ：Harbor仓库镜像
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
  --file_name
    optional    string    query    **参数解释**:
    文件名称过滤查询(支持模糊匹配)
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-256位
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
    **取值范围**:
    字符长度0-256位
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
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListImageFiles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListImageFiles --skeleton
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
    "file_name": "value",
    "image_name": "value",
    "image_type": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "tag_name": "value"
  }
}
```

```bash
hcloud HSS ListImageFiles --cli-profile=profileName --cli-jsonInput=request.json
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
    字符长度1-65535
  data_list.[N].file_name
    string    **参数解释**:
    文件名称
    **取值范围**:
    字符长度1-256
  data_list.[N].file_path
    string    **参数解释**:
    文件路径
    **取值范围**:
    字符长度1-256
  data_list.[N].size
    integer    **参数解释**:
    文件大小
    **取值范围**:
    最小值0，最大值2147483547
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "file_name": "ld.gold",
      "file_path": "/usr/bin/",
      "size": 5354296
    },
    {
      "file_name": "dwp",
      "file_path": "/usr/bin/",
      "size": 3178200
    },
    {
      "file_name": "libcrypto.so.1.0.2k",
      "file_path": "/usr/lib64/",
      "size": 2513000
    },
    {
      "file_name": "libc-2.17.so",
      "file_path": "/usr/lib64/",
      "size": 2151672
    },
    {
      "file_name": "libdb-5.3.so",
      "file_path": "/usr/lib64/",
      "size": 1850464
    },
    {
      "file_name": "libpython2.7.so.1.0",
      "file_path": "/usr/lib64/",
      "size": 1847496
    },
    {
      "file_name": "libgio-2.0.so.0.5600.1",
      "file_path": "/usr/lib64/",
      "size": 1722848
    },
    {
      "file_name": "libopcodes-2.27-34.base.el7.so",
      "file_path": "/usr/lib64/",
      "size": 1686744
    },
    {
      "file_name": "systemd",
      "file_path": "/usr/lib/systemd/",
      "size": 1620416
    },
    {
      "file_name": "systemd-analyze",
      "file_path": "/usr/bin/",
      "size": 1550080
    }
  ],
  "total_num": 50
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
