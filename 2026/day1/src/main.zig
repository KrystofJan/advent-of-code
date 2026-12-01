const std = @import("std");
const Allocator = std.mem.Allocator;

pub fn main(init: std.process.Init) !void {
    const io = init.io;
    const arena = init.arena.allocator();
    // Prints to stderr, unbuffered, ignoring potential errors.
    std.debug.print("All your {s} are belong to us.\n", .{"codebase"});
    const cwd = std.Io.Dir.cwd();

    const contents = try cwd.readFileAlloc(io, "input", arena, .unlimited);
    var lineIter = std.mem.splitScalar(u8, contents, '\n');

    var lineList: std.ArrayList(u32) = .empty;
    while (lineIter.next()) |line| {
        if (line.len == 0) {
            break;
        }
        const intValue = try std.fmt.parseUnsigned(u32, line, 10);
        try lineList.append(arena, intValue);
    }

    const top3: [3]u32 = try findTopN(u32, &lineList, 3, arena);
    std.debug.print("--- Top: {} ---\n", .{product(u32, 3, top3)});

    const bot3: [3]u32 = try findBotN(u32, &lineList, 3, arena);
    std.debug.print("--- Bot: {} ---", .{product(u32, 3, bot3)});
}

pub fn product(comptime T: type, size: comptime_int, arr: [size]T) T {
    var prod: T = 1;
    for (arr) |num| {
        prod *= num;
    }
    return prod;
}

pub fn findTopN(comptime T: type, content: *std.ArrayList(T), n: comptime_int, allocator: Allocator) ![n]T {
    var map: std.AutoHashMap(T, T) = .init(allocator);
    defer map.deinit();

    for (content.*.items) |item| {
        const x = try map.getOrPut(item);
        if (x.found_existing) {
            x.value_ptr.* += 1;
        } else {
            x.value_ptr.* = 1;
        }
    }

    var i: usize = 0;
    var result: [n]T = @splat(0);
    while (i < n) : (i += 1) {
        var iterator = map.iterator();
        var max: u32 = 1;
        var maxKey: u32 = content.*.items[0];
        while (iterator.next()) |entry| {
            if (entry.value_ptr.* >= max) {
                maxKey = entry.key_ptr.*;
                max = entry.value_ptr.*;
            }
        }
        const succ = map.remove(maxKey);
        if (!succ) {
            return error.IdkImGay;
        }
        result[i] = maxKey;
    }
    return result;
}

pub fn findBotN(comptime T: type, content: *std.ArrayList(T), n: comptime_int, allocator: Allocator) ![n]T {
    var map: std.AutoHashMap(T, T) = .init(allocator);
    defer map.deinit();

    for (content.*.items) |item| {
        const x = try map.getOrPut(item);
        if (x.found_existing) {
            x.value_ptr.* += 1;
        } else {
            x.value_ptr.* = 1;
        }
    }

    var i: usize = 0;
    var result: [n]T = @splat(0);
    while (i < n) : (i += 1) {
        var iterator = map.iterator();
        var min: u32 = std.math.maxInt(u32);
        var minKey: u32 = content.*.items[0];
        while (iterator.next()) |entry| {
            if (entry.value_ptr.* < min) {
                minKey = entry.key_ptr.*;
                min = entry.value_ptr.*;
            }
        }
        const succ = map.remove(minKey);
        if (!succ) {
            std.debug.print("{}, {}", .{ minKey, min });
            return error.IdkImGay;
        }
        result[i] = minKey;
    }
    return result;
}
