// SPDX-License-Identifier: AGPL-3.0-or-later

using Content.Goobstation.Common.ServerCurrency;
using Content.Server.Destructible;
using Content.Server.Destructible.Thresholds.Behaviors;
using Robust.Shared.Player;

namespace Content.Goobstation.Server.ServerCurrency;

[DataDefinition]
public sealed partial class GiveGoobcoinsToKillerBehaviour : IThresholdBehavior
{
    [DataField]
    public int Amount = 1;

    public void Execute(EntityUid owner, DestructibleSystem system, EntityUid? cause = null)
    {
        // MilkyWay: Goobcoins / ServerCurrency disabled
    }
}
