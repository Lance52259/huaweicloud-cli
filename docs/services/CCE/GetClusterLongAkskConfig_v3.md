# GetClusterLongAkskConfig

该API用于获取集群longaksk的配置。

- 云服务：CCE（CCE）
- 接口版本：v3
- 请求方式：`GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/longaksk/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID，获取方式请参见[如何获取接口URI中参数](cce_02_0271.xml)。
```

## 请求示例

```bash
hcloud CCE GetClusterLongAkskConfig/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  hasUploadedLongAKSK
    boolean    **参数解释：**
    集群是否上传了LongAKSK。
    **约束限制：**
    不涉及
    **取值范围：**
    - false: 未上传LongAKSK
    - true: 已上传LongAKSK
    
    **默认取值：**
    不涉及
  enableLongAKSK
    boolean    **参数解释：**
    是否启用LongAKSK，启用后在集群kube-system命名空间下会创建名称为paas.longaksk的密钥，关闭则会删除该密钥。
    **约束限制：**
    不涉及
    **取值范围：**
    - false: 禁用LongAKSK
    - true: 启用LongAKSK
    
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enableLongAKSK": true,
  "hasUploadedLongAKSK": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
