# UpdateAntiVirusSwitch

修改反病毒开关

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/anti-virus/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID，用户根据组织规划企业项目，对应的ID为企业项目ID，可通过[如何获取企业项目ID](cfw_02_0027.xml)获取，用户未开启企业项目时为0
  --anti_virus_status
    required    integer    body    参数解释：
    反病毒开关状态，为必传参数
    约束限制：
    不涉及
    取值范围：
    0：开启
    1：关闭
    默认取值：
    不涉及
  --object_id
    required    string    body    防护对象ID，为必传参数
```

## 请求示例

```bash
hcloud CFW UpdateAntiVirusSwitch --cli-profile=profileName --project_id=value --anti_virus_status=1 --object_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.id
    string    数据id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "id": "1b90f031-0c7b-4f25-95e2-b6d9940d269e"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
