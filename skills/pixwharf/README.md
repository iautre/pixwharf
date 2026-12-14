# pixwharf skill

A WorkBuddy / Claude-style skill that teaches an AI assistant what pixwharf is, what it can do, and how to drive it through MCP tools or its REST API.

The skill is plain Markdown plus two reference files. Installing it only copies those files into the local skill directory — nothing is executed and no credentials are touched.

## Install

One command, no clone needed:

```bash
curl -fsSL https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf/install.sh | bash
```

From a clone:

```bash
git clone https://github.com/iautre/pixwharf.git
bash pixwharf/skills/pixwharf/install.sh
```

Both forms copy into `~/.workbuddy/skills/pixwharf`. Restart WorkBuddy afterwards so the skill list reloads, then confirm under **Settings → Skills → Installed**.

If you already have a `pixwharf` skill installed, the installer moves it to `pixwharf.bak.<timestamp>` instead of overwriting it.

### Options

| Variable | Default | Purpose |
| --- | --- | --- |
| `PIXWHARF_SKILL_DIR` | `~/.workbuddy/skills/pixwharf` | install destination, e.g. a project-level `.workbuddy/skills/pixwharf` |
| `PIXWHARF_SKILL_RAW` | `https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf` | download base, for forks or the cnb.cool mirror |

Install into a project instead of globally:

```bash
PIXWHARF_SKILL_DIR="$PWD/.workbuddy/skills/pixwharf" bash skills/pixwharf/install.sh
```

## What's inside

| File | Contents |
| --- | --- |
| `SKILL.md` | overview, core concepts (key / public link / app / driver / auth), capabilities, MCP and REST usage, common workflows, gotchas |
| `references/mcp-tools.md` | all 11 `pixwharf_*` MCP tools: inputs, outputs, limits |
| `references/api-and-config.md` | REST and auth v1 endpoints, external-system endpoints, environment variables, deployment notes |

## Using it

Once installed, the assistant picks the skill up automatically when you ask things like:

- "what is pixwharf and how do I upload a file to it?"
- "list the images tagged `cat` and give me their links"
- "connect my MCP client to pixwharf and upload this picture"
- "which env vars does pixwharf need for https?"

The skill describes a *running* pixwharf instance. To actually call it, point your MCP client at `http://<host>/mcp` and authenticate with a Bearer token from `POST /api/v1/sessions`.

## Uninstall

```bash
rm -rf ~/.workbuddy/skills/pixwharf
```

## 中文速查

一条命令安装（无需克隆）：

```bash
curl -fsSL https://raw.githubusercontent.com/iautre/pixwharf/main/skills/pixwharf/install.sh | bash
```

装到 `~/.workbuddy/skills/pixwharf`，重启 WorkBuddy 后在 **设置 → 技能 → 已安装** 里可见。已有同名 skill 会被自动备份为 `pixwharf.bak.<时间戳>`，不会直接覆盖。

仓库克隆后也可以直接跑 `bash skills/pixwharf/install.sh`；想装到项目内就用 `PIXWHARF_SKILL_DIR="$PWD/.workbuddy/skills/pixwharf"`。
