# CreateDrugLigandSvg

生成分子SVG图

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/svg`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --smiles
    required    string    body    分子SMILES表达式
  --alerts
    optional    string    body    高亮子结构编号
  --bgcolor
    optional    string    body    背景颜色
  --bgopacity
    optional    number    body    背景透明度
  --ccolor
    optional    string    body    碳颜色
  --fgcolor
    optional    string    body    前景色
  --height
    optional    integer    body    svg高度
  --ncolor
    optional    string    body    氮颜色
  --ncols
    optional    integer    body    显示的列数
  --ocolor
    optional    string    body    氧颜色
  --scaffold
    optional    string    body    分子骨架smiles表达式
  --size
    optional    integer    body    尺寸
  --width
    optional    integer    body    svg宽度
```

## 请求示例

1. 执行 `hcloud eiHealth CreateDrugLigandSvg/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateDrugLigandSvg/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alerts": "value",
    "bgcolor": "value",
    "bgopacity": 1,
    "ccolor": "value",
    "fgcolor": "value",
    "height": 1,
    "ncolor": "value",
    "ncols": 1,
    "ocolor": "value",
    "scaffold": "value",
    "size": 1,
    "smiles": "value",
    "width": 1
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateDrugLigandSvg/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
