# ChangeSensitiveInfo

敏感信息操作处理。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/sensitive/operate`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --image_type
    required    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：私有镜像仓库
    - shared_image：共享镜像仓库
    - instance_image：企业镜像
    - cicd：cicd镜像
    - harbor：Harbor仓库镜像
    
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
  --sensitive_info_id
    required    string    body    **参数解释**:
    敏感信息编号
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --operate_type
    optional    string    body    **参数解释**:
    操作敏感信息详情，处理方式
    **约束限制**:
    不涉及
    **取值范围**:
    - ignore：忽略
    - do_not_ignore：取消忽略
    
    **默认取值**:
    do_not_ignore
```

## 请求示例

1. 执行 `hcloud HSS ChangeSensitiveInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeSensitiveInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "operate_type": "value",
    "sensitive_info_id": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "image_type": "value"
  }
}
```

```bash
hcloud HSS ChangeSensitiveInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
