import SwiftUI

/// What was recognized in the files just added, by kind, each with the
/// formats it can become, a tap away from converting.
struct ConvertToSheet: View {
    @EnvironmentObject private var queue: Queue
    @Environment(\.palette) private var p
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        let kinds = queue.freshKinds.filter { !queue.items(of: $0).isEmpty }
        VStack(alignment: .leading, spacing: 0) {
            Text("转换为")
                .font(.rounded(26, .heavy))
                .tracking(-0.3)
                .foregroundStyle(p.ink)
                .padding(.horizontal, 20)
                .padding(.top, 26)
                .padding(.bottom, 8)
            ScrollView {
                VStack(alignment: .leading, spacing: 24) {
                    if kinds.count > 1 && !queue.commonTargets.isEmpty {
                        VStack(alignment: .leading, spacing: 10) {
                            HStack(spacing: 10) {
                                Image(systemName: "square.stack.3d.up.fill")
                                    .font(.system(size: 12, weight: .bold))
                                    .foregroundStyle(p.accent)
                                    .frame(width: 26, height: 26)
                                    .sticker(p.skyTint, radius: 9, lift: 2, width: 1.5)
                                Text("全部转为").font(.rounded(15, .heavy)).foregroundStyle(p.ink)
                                Spacer()
                                Text("\(queue.items.count) 个").font(.system(size: 12)).foregroundStyle(p.faint)
                            }
                            FormatGrid(choices: queue.commonTargets, selected: queue.allTarget, group: "all") { id in
                                queue.setAllTarget(queue.allTarget == id ? nil : id)
                            }
                        }
                    }
                    ForEach(kinds) { kind in
                        VStack(alignment: .leading, spacing: 10) {
                            HStack(spacing: 10) {
                                KindBadge(kind: kind, size: 26)
                                Text(kind.title).font(.rounded(15, .heavy)).foregroundStyle(p.ink)
                                Spacer()
                                Text("\(queue.items(of: kind).count) 个 · \(queue.extensions(kind))")
                                    .font(.system(size: 12)).monospacedDigit()
                                    .foregroundStyle(p.faint)
                                    .lineLimit(1)
                            }
                            let choices = queue.groupChoices(kind)
                            let all = queue.allTarget.flatMap { choices.contains($0) ? $0 : nil }
                            FormatGrid(choices: choices, selected: all == nil ? queue.groupTarget(kind) : nil, group: kind.rawValue) { id in
                                queue.setGroupTarget(kind, id)
                            }
                        }
                    }
                }
                .padding(.horizontal, 20)
                .padding(.top, 8)
                .padding(.bottom, 16)
            }
            HStack(spacing: 10) {
                Button { dismiss() } label: {
                    Text("稍后")
                        .font(.rounded(16, .bold))
                        .foregroundStyle(p.ink)
                        .padding(.horizontal, 22).frame(height: 52)
                }
                .buttonStyle(StickerButtonStyle(fill: p.surface, radius: 15, lift: 3))
                Button {
                    dismiss()
                    queue.start()
                } label: {
                    Label("转换 \(queue.pending.count) 个文件", systemImage: "arrow.triangle.2.circlepath")
                        .font(.rounded(16, .heavy))
                        .foregroundStyle(p.accentInk)
                        .frame(maxWidth: .infinity).frame(height: 52)
                }
                .buttonStyle(StickerButtonStyle(fill: p.accent, radius: 15, lift: 4))
                .disabled(queue.running)
            }
            .padding(.horizontal, 20)
            .padding(.top, 8)
            .padding(.bottom, 14)
        }
        .presentationDetents(detents(kinds))
        .presentationDragIndicator(.visible)
    }

    private func detents(_ kinds: [FileKind]) -> Set<PresentationDetent> {
        var h: CGFloat = 26 + 46 + 16 + 82
        for (i, k) in kinds.enumerated() {
            let rows = CGFloat((queue.groupChoices(k).count + 3) / 4)
            h += 36 + rows * 52 + (rows - 1) * 10 + (i > 0 ? 24 : 0)
        }
        if kinds.count > 1 && !queue.commonTargets.isEmpty {
            h += 36 + CGFloat((queue.commonTargets.count + 3) / 4) * 62 + 24
        }
        return [.height(min(h + 20, 720)), .large]
    }
}

/// The options of the formats a kind's files go to: only those that matter.
struct OptionsSheet: View {
    @EnvironmentObject private var queue: Queue
    @EnvironmentObject private var settings: AppSettings
    @Environment(\.palette) private var p
    @Environment(\.dismiss) private var dismiss
    var kind: FileKind

    var body: some View {
        let targets = queue.targetsInUse(kind)
        let o = OptionSet.relevant(kind: kind, targets: targets)
        let labels = targets.compactMap { Formats.format($0)?.label }.sorted().joined(separator: "、")
        NavigationStack {
            Form {
                let limited = kind == .image && !targets.isDisjoint(with: ["jpg", "webp"])
                if limited { LimitControls() }
                if o.quality && (!limited || !settings.limitEnabled || !targets.isSubset(of: ["jpg","webp"])) {
                    Section("画质") {
                        HStack {
                            Slider(value: $settings.quality, in: 0.1...1, step: 0.05)
                            Text("\(Int(settings.quality * 100))")
                                .font(.system(size: 15, weight: .semibold)).monospacedDigit()
                                .foregroundStyle(p.muted)
                                .frame(width: 38, alignment: .trailing)
                        }
                    }
                    .listRowBackground(p.surface)
                }
                if o.scale {
                    Section("尺寸") {
                        Picker("尺寸", selection: $settings.scale) {
                            Text("原始").tag(1.0)
                            Text("75%").tag(0.75)
                            Text("50%").tag(0.5)
                            Text("25%").tag(0.25)
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                    }
                    .listRowBackground(p.surface)
                }
                if o.resolution {
                    Section("分辨率") {
                        Picker("分辨率", selection: $settings.resolution) {
                            Text("原始").tag("original")
                            Text("1080p").tag("1080")
                            Text("720p").tag("720")
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                    }
                    .listRowBackground(p.surface)
                }
                if o.bitDepth || o.mono {
                    Section("声音") {
                        if o.bitDepth {
                            Picker("位深", selection: $settings.bitDepth) {
                                Text("16 位").tag(16)
                                Text("24 位").tag(24)
                            }
                        }
                        if o.mono { Toggle("单声道", isOn: $settings.mono) }
                    }
                    .listRowBackground(p.surface)
                }
                if o.indent {
                    Section("缩进") {
                        Picker("缩进", selection: $settings.indent) {
                            Text("2 空格").tag(2)
                            Text("4 空格").tag(4)
                            Text("紧凑").tag(0)
                        }
                        .pickerStyle(.segmented)
                        .labelsHidden()
                    }
                    .listRowBackground(p.surface)
                }
            }
            .scrollContentBackground(.hidden)
            .background(p.bg)
            .navigationTitle("\(kind.title)选项")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .topBarLeading) {
                    Text("→ \(labels)").font(.system(size: 13, weight: .bold)).foregroundStyle(p.muted)
                }
                ToolbarItem(placement: .confirmationAction) {
                    Button("完成", systemImage: "checkmark") { dismiss() }
                }
            }
        }
        .presentationDetents([.medium, .large])
        .onChange(of: settings.options) { queue.invalidate(kind) }
    }
}

struct LimitControls: View {
    @EnvironmentObject var settings: AppSettings
    var body: some View {
        Section {
            Toggle("限制图片大小", isOn: $settings.limitEnabled)
            if settings.limitEnabled {
                HStack {
                    Text("每张上限")
                    TextField("500", text: $settings.limitKB).keyboardType(.numberPad).multilineTextAlignment(.trailing)
                    Text("KB")
                }
                if settings.limitBytes == 0 { Text("请输入 1 至 1000000 的整数").foregroundStyle(.red) }
            }
        } footer: { Text("JPG / WebP 自动调画质，缩小前先询问。") }
    }
}

struct ImagePresets: View {
    @EnvironmentObject var settings: AppSettings
    @EnvironmentObject var queue: Queue
    @State private var name = ""
    @State private var editing: String?
    @State private var target = "jpg"

    var body: some View {
        Form {
            Section("常用设置") {
                ForEach(settings.presets.keys.sorted(), id: \.self) { key in
                    HStack {
                        Text(key)
                        Spacer()
                        Button("套用") { queue.applyPreset(key) }.disabled(queue.running)
                        Button("编辑") {
                            queue.applyPreset(key)
                            editing = key; name = key; target = settings.defaultTarget(.image)
                        }.disabled(queue.running)
                        Button("删除", role: .destructive) {
                            settings.presets.removeValue(forKey: key)
                            if editing == key { editing = nil; name = "" }
                        }
                    }.buttonStyle(.borderless)
                }
            }
            Section("以当前设置为基础") {
                TextField("预设名称", text: $name)
                Picker("图片格式", selection: $target) {
                    ForEach(Formats.writableImages.sorted() + ["pdf"], id: \.self) { Text($0.uppercased()).tag($0) }
                }
                TextField("文件名后缀", text: $settings.suffix)
                Picker("尺寸", selection: $settings.scale) {
                    ForEach([1.0,0.75,0.5,0.25], id: \.self) { Text("\(Int($0 * 100))%").tag($0) }
                }
                if !settings.limitEnabled || !["jpg","webp"].contains(target) {
                    Slider(value: $settings.quality, in: 0.1...1) { Text("画质") }
                    Text("画质 \(Int(settings.quality*100))")
                }
            }
            if ["jpg","webp"].contains(target) { LimitControls() }
            let key = name.trimmingCharacters(in: .whitespacesAndNewlines)
            Button(editing == nil ? "保存预设" : "更新预设") {
                if let old = editing, old != key { settings.presets.removeValue(forKey: old) }
                settings.presets[key] = .init(target: target, suffix: settings.suffix, kb: settings.limitKB,
                    scale: settings.scale, quality: settings.quality, limited: settings.limitEnabled && ["jpg","webp"].contains(target))
                name = ""; editing = nil
            }.disabled(key.isEmpty || (key != editing && settings.presets[key] != nil) ||
                       (settings.limitEnabled && ["jpg","webp"].contains(target) && settings.limitBytes == 0))
        }
        .navigationTitle("图片预设")
        .onAppear { target = queue.items(of: .image).isEmpty ? settings.defaultTarget(.image) : queue.groupTarget(.image) }
    }
}

struct MergePages: View {
    @EnvironmentObject var queue: Queue
    @Environment(\.dismiss) private var dismiss
    @State var items: [QueueItem]
    @State private var turns: [UUID:Int] = [:]
    var body: some View {
        NavigationStack {
            List {
                ForEach(items) { item in
                    HStack {
                        Text(item.name)
                        Spacer()
                        Button("旋转 \(turns[item.id, default: 0] * 90)°") {
                            turns[item.id] = (turns[item.id, default: 0]+1)%4
                        }.buttonStyle(.borderless)
                    }
                }.onMove { items.move(fromOffsets: $0, toOffset: $1) }
                 .onDelete { items.remove(atOffsets: $0) }
            }.environment(\.editMode, .constant(.active))
            .navigationTitle("多图合成 PDF")
            .navigationBarTitleDisplayMode(.inline)
            .toolbar {
                ToolbarItem(placement: .cancellationAction) { Button("取消") { dismiss() } }
                ToolbarItem(placement: .confirmationAction) {
                    Button("合并 \(items.count) 页") {
                        queue.merge(items.map { ($0.url, turns[$0.id, default: 0]) })
                        dismiss()
                    }.disabled(items.isEmpty)
                }
            }
        }
    }
}
