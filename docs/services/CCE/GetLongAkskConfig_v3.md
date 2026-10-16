# GetLongAkskConfig

该API用于获取项目LongAKSK的配置。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/longaksk/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CCE GetLongAkskConfig/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hasUploadedLongAKSK
    boolean    **参数解释：**
    项目是否上传了LongAKSK。
    **约束限制：**
    不涉及
    **取值范围：**
    - false: 未上传LongAKSK
    - true: 已上传LongAKSK
    
    **默认取值：**
    不涉及
  enableLongAKSKInNewCluster
    boolean    **参数解释：**
    新建集群是否启用LongAKSK。
    **约束限制：**
    不涉及
    **取值范围：**
    - false: 新建集群不启用LongAKSK
    - true: 新建集群启用LongAKSK
    
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enableLongAKSKInNewCluster": true,
  "hasUploadedLongAKSK": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
