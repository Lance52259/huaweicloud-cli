# ShowDrugLigandPreviewTask

查询配体文件预览任务

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/preview/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --task_id
    required    string    path    任务ID，通过创建任务接口取得。
```

## 请求示例

```bash
hcloud eiHealth ShowDrugLigandPreviewTask/v1 --cli-profile=profileName --project_id=value --eihealth_project_id=value --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务状态
  result.count
    integer    已知的配体数量
  result.ligands.[N].index
    integer    配体索引（从0起编号）
  result.ligands.[N].name
    string    配体名称，若无名称则自动命名，格式为UNK+索引（从1起编号）
  result.ligands.[N].success
    boolean    解析是否成功
  result.ligands.[N].smiles
    string    分子SMILES表达式
  result.ligands.[N].formula
    string    配体分子的化学式
  result.ligands.[N].is_3d
    boolean    标识原始数据是否为3D
  result.ligands.[N].structure.format
    string    配体格式，即文件后缀名
  result.ligands.[N].structure.compressed
    boolean    是否压缩
  result.ligands.[N].structure.data
    string    结构数据，如压缩则需要解码、解压处理（ASCII Encode -> Base64 Decode -> GZip Inflate -> UTF-8 Decode）以得到原始字符串；如未压缩则为原始字符串
  result.ligands.[N].reason
    string    解析失败的理由
  result.has_more
    boolean    文件中是否还有更多配体没有处理；即当前数量是否表示整个文件的配体数量，若该值为false则表该配体文件含有count数量个配体；若该值为true则表示改配体文件含有大于count数量个配体（即count不完全统计）；例如：count=100且has_more=true，则前端可显示该配体文件含有"100+个"小分子
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "running"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
