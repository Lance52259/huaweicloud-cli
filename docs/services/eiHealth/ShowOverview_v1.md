# ShowOverview

获取医疗平台信息

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/system/overview`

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
hcloud eiHealth ShowOverview/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    平台ID
  storage
    integer    存储量，单位：byte
  project_num
    integer    项目总数
  charge_mode
    integer    计费模式
  is_arrears
    boolean    是否欠费
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "charge_mode": 2,
  "id": "id",
  "is_arrears": false,
  "project_num": 5,
  "storage": 64
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
