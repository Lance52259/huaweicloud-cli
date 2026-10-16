# UpdateVideoGroup

更新视频源分组

- 云服务：VIAS（VIAS）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/video-group/{{video_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --video_group_id
    required    string    path    已创建成功的视频源分组id。只能由小写英文字母(a~z)、数字(0~9)、中划线(-)、下划线(\_)组成长度范围是[4,36]
  --video_source_ids.[N]
    required    array<string>    body    分组中的视频源id集。id个数需在1~50，每个id只能由小写英文字母(a~z,)、数字(0~9)、中划线(-)、下划线(\_)组成长度范围为[4, 36]
  --description
    optional    string    body    描述。如不传入则不修改描述。
  --video_group_name
    optional    string    body    视频源分组名称。如不传入则不修改名称，传入则只能由中文、中划线(-)、下划线(\_)、英文字母(a~z)、数字(0~9)组成长度范围为[1, 20]
```

## 请求示例

1. 执行 `hcloud VIAS UpdateVideoGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIAS UpdateVideoGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "video_group_name": "value",
    "video_source_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "video_group_id": "value"
  }
}
```

```bash
hcloud VIAS UpdateVideoGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
